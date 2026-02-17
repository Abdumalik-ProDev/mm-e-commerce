package service

import (
	"context"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"go-commerce/internal/application/dto"
	"go-commerce/internal/application/ports"
	"go-commerce/internal/domain/common"
	"go-commerce/internal/domain/user"
)

type UserService interface {
	GetMe(ctx context.Context) (*dto.UserResponse, error)
	UpdateMe(ctx context.Context, req dto.UpdateProfileRequest) error
	ListUsers(ctx context.Context, page, size int, role string) ([]dto.UserResponse, common.PageMeta, error)
	CreateSeller(ctx context.Context, req dto.CreateSellerRequest) (*dto.UserResponse, error)
}

type userService struct {
	users     user.Repository
	hasher    ports.PasswordHasher
	validator *validator.Validate
}

func NewUserService(users user.Repository, hasher ports.PasswordHasher) UserService {
	return &userService{users: users, hasher: hasher, validator: validator.New()}
}

func (s *userService) GetMe(ctx context.Context) (*dto.UserResponse, error) {
	actor, err := MustActor(ctx)
	if err != nil {
		return nil, err
	}
	u, err := s.users.GetByID(ctx, actor.UserID)
	if err != nil || u == nil {
		return nil, common.NewAppError(common.CodeNotFound, "user not found", err)
	}
	return &dto.UserResponse{ID: u.ID, Email: u.Email, FullName: u.FullName, Role: u.Role}, nil
}

func (s *userService) UpdateMe(ctx context.Context, req dto.UpdateProfileRequest) error {
	if err := s.validator.Struct(req); err != nil {
		return common.NewAppError(common.CodeValidation, "invalid payload", err)
	}
	actor, err := MustActor(ctx)
	if err != nil {
		return err
	}
	if err := s.users.UpdateProfile(ctx, actor.UserID, req.FullName); err != nil {
		return common.NewAppError(common.CodeInternal, "update profile", err)
	}
	return nil
}

func (s *userService) ListUsers(ctx context.Context, page, size int, role string) ([]dto.UserResponse, common.PageMeta, error) {
	actor, err := MustActor(ctx)
	if err != nil {
		return nil, common.PageMeta{}, err
	}
	if actor.Role != common.RoleAdmin {
		return nil, common.PageMeta{}, common.NewAppError(common.CodeForbidden, "admin access required", nil)
	}
	pagination := common.Pagination{Page: page, Size: size}.Normalize()
	var rolePtr *common.Role
	if role != "" {
		r := common.Role(role)
		rolePtr = &r
	}
	users, total, err := s.users.List(ctx, pagination, rolePtr)
	if err != nil {
		return nil, common.PageMeta{}, common.NewAppError(common.CodeInternal, "list users", err)
	}
	out := make([]dto.UserResponse, 0, len(users))
	for _, u := range users {
		out = append(out, dto.UserResponse{ID: u.ID, Email: u.Email, FullName: u.FullName, Role: u.Role})
	}
	return out, common.PageMeta{Page: pagination.Page, Size: pagination.Size, Total: total}, nil
}

func (s *userService) CreateSeller(ctx context.Context, req dto.CreateSellerRequest) (*dto.UserResponse, error) {
	actor, err := MustActor(ctx)
	if err != nil {
		return nil, err
	}
	if actor.Role != common.RoleAdmin {
		return nil, common.NewAppError(common.CodeForbidden, "admin access required", nil)
	}
	if err := s.validator.Struct(req); err != nil {
		return nil, common.NewAppError(common.CodeValidation, "invalid payload", err)
	}
	hash, err := s.hasher.Hash(ctx, req.Password)
	if err != nil {
		return nil, common.NewAppError(common.CodeInternal, "hash password", err)
	}
	now := time.Now().UTC()
	u := &user.User{
		ID:           uuid.NewString(),
		Email:        strings.ToLower(req.Email),
		PasswordHash: hash,
		FullName:     req.FullName,
		Role:         common.RoleSeller,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, common.NewAppError(common.CodeInternal, "create seller", err)
	}
	return &dto.UserResponse{ID: u.ID, Email: u.Email, FullName: u.FullName, Role: u.Role}, nil
}
