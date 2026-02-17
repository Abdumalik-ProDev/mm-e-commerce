package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"go-commerce/internal/application/dto"
	"go-commerce/internal/application/ports"
	"go-commerce/internal/domain/common"
	"go-commerce/internal/domain/user"
)

type AuthService interface {
	Register(ctx context.Context, req dto.RegisterRequest) (*dto.UserResponse, error)
	Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error)
	Refresh(ctx context.Context, req dto.RefreshRequest) (*dto.AuthResponse, error)
	Logout(ctx context.Context, refreshToken string) error
}

type authService struct {
	users     user.Repository
	sessions  user.RefreshSessionRepository
	hasher    ports.PasswordHasher
	tokenMgr  ports.TokenManager
	validator *validator.Validate
}

func NewAuthService(users user.Repository, sessions user.RefreshSessionRepository, hasher ports.PasswordHasher, tokenMgr ports.TokenManager) AuthService {
	return &authService{
		users:     users,
		sessions:  sessions,
		hasher:    hasher,
		tokenMgr:  tokenMgr,
		validator: validator.New(),
	}
}

func (s *authService) Register(ctx context.Context, req dto.RegisterRequest) (*dto.UserResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, common.NewAppError(common.CodeValidation, "invalid registration payload", err)
	}
	if req.Role == "" {
		req.Role = common.RoleCustomer
	}
	if req.Role == common.RoleAdmin {
		return nil, common.NewAppError(common.CodeForbidden, "admin registration is not allowed", nil)
	}
	existing, err := s.users.GetByEmail(ctx, strings.ToLower(req.Email))
	if err == nil && existing != nil {
		return nil, common.NewAppError(common.CodeConflict, "email already in use", nil)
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
		Role:         req.Role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.users.Create(ctx, u); err != nil {
		if common.IsAppError(err, common.CodeConflict) {
			return nil, err
		}
		return nil, common.NewAppError(common.CodeInternal, "create user", err)
	}
	return &dto.UserResponse{ID: u.ID, Email: u.Email, FullName: u.FullName, Role: u.Role}, nil
}

func (s *authService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, common.NewAppError(common.CodeValidation, "invalid login payload", err)
	}
	u, err := s.users.GetByEmail(ctx, strings.ToLower(req.Email))
	if err != nil || u == nil {
		return nil, common.NewAppError(common.CodeUnauthorized, "invalid credentials", nil)
	}
	if err := s.hasher.Compare(ctx, u.PasswordHash, req.Password); err != nil {
		return nil, common.NewAppError(common.CodeUnauthorized, "invalid credentials", nil)
	}
	access, accessExp, err := s.tokenMgr.GenerateAccessToken(ctx, u.ID, u.Role)
	if err != nil {
		return nil, common.NewAppError(common.CodeInternal, "generate access token", err)
	}
	refresh, tokenID, refreshExp, err := s.tokenMgr.GenerateRefreshToken(ctx, u.ID, u.Role)
	if err != nil {
		return nil, common.NewAppError(common.CodeInternal, "generate refresh token", err)
	}
	if err := s.sessions.Save(ctx, user.RefreshSession{UserID: u.ID, TokenID: tokenID, ExpiresAt: refreshExp}); err != nil {
		return nil, common.NewAppError(common.CodeInternal, "save refresh session", err)
	}
	return &dto.AuthResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresInSec: int64(time.Until(accessExp).Seconds()),
	}, nil
}

func (s *authService) Refresh(ctx context.Context, req dto.RefreshRequest) (*dto.AuthResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, common.NewAppError(common.CodeValidation, "invalid refresh payload", err)
	}
	claims, err := s.tokenMgr.ParseToken(req.RefreshToken)
	if err != nil {
		return nil, common.NewAppError(common.CodeUnauthorized, "invalid refresh token", err)
	}
	exists, err := s.sessions.Exists(ctx, claims.UserID, claims.TokenID)
	if err != nil {
		return nil, common.NewAppError(common.CodeInternal, "read refresh session", err)
	}
	if !exists {
		return nil, common.NewAppError(common.CodeUnauthorized, "refresh token revoked", nil)
	}
	u, err := s.users.GetByID(ctx, claims.UserID)
	if err != nil || u == nil {
		return nil, common.NewAppError(common.CodeUnauthorized, "user not found", err)
	}
	newAccess, accessExp, err := s.tokenMgr.GenerateAccessToken(ctx, u.ID, u.Role)
	if err != nil {
		return nil, common.NewAppError(common.CodeInternal, "generate access token", err)
	}
	newRefresh, newTokenID, refreshExp, err := s.tokenMgr.GenerateRefreshToken(ctx, u.ID, u.Role)
	if err != nil {
		return nil, common.NewAppError(common.CodeInternal, "generate refresh token", err)
	}
	_ = s.sessions.Delete(ctx, claims.UserID, claims.TokenID)
	if err := s.sessions.Save(ctx, user.RefreshSession{UserID: u.ID, TokenID: newTokenID, ExpiresAt: refreshExp}); err != nil {
		return nil, common.NewAppError(common.CodeInternal, "save refresh session", err)
	}
	return &dto.AuthResponse{AccessToken: newAccess, RefreshToken: newRefresh, ExpiresInSec: int64(time.Until(accessExp).Seconds())}, nil
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return common.NewAppError(common.CodeValidation, "refresh token is required", nil)
	}
	claims, err := s.tokenMgr.ParseToken(refreshToken)
	if err != nil {
		return common.NewAppError(common.CodeUnauthorized, "invalid refresh token", err)
	}
	if err := s.sessions.Delete(ctx, claims.UserID, claims.TokenID); err != nil && !errors.Is(err, context.Canceled) {
		return common.NewAppError(common.CodeInternal, "delete refresh session", err)
	}
	return nil
}
