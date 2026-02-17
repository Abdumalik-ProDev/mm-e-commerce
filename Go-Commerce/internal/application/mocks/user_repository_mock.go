package mocks

import (
	"context"

	"go-commerce/internal/domain/common"
	"go-commerce/internal/domain/user"
)

type UserRepositoryMock struct {
	CreateFn        func(ctx context.Context, u *user.User) error
	GetByIDFn       func(ctx context.Context, id string) (*user.User, error)
	GetByEmailFn    func(ctx context.Context, email string) (*user.User, error)
	UpdateProfileFn func(ctx context.Context, id, fullName string) error
	ListFn          func(ctx context.Context, pagination common.Pagination, role *common.Role) ([]user.User, int, error)
}

func (m *UserRepositoryMock) Create(ctx context.Context, u *user.User) error {
	return m.CreateFn(ctx, u)
}

func (m *UserRepositoryMock) GetByID(ctx context.Context, id string) (*user.User, error) {
	return m.GetByIDFn(ctx, id)
}

func (m *UserRepositoryMock) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	return m.GetByEmailFn(ctx, email)
}

func (m *UserRepositoryMock) UpdateProfile(ctx context.Context, id, fullName string) error {
	return m.UpdateProfileFn(ctx, id, fullName)
}

func (m *UserRepositoryMock) List(ctx context.Context, pagination common.Pagination, role *common.Role) ([]user.User, int, error) {
	return m.ListFn(ctx, pagination, role)
}

type RefreshSessionRepositoryMock struct {
	SaveFn   func(ctx context.Context, session user.RefreshSession) error
	ExistsFn func(ctx context.Context, userID, tokenID string) (bool, error)
	DeleteFn func(ctx context.Context, userID, tokenID string) error
}

func (m *RefreshSessionRepositoryMock) Save(ctx context.Context, session user.RefreshSession) error {
	return m.SaveFn(ctx, session)
}

func (m *RefreshSessionRepositoryMock) Exists(ctx context.Context, userID, tokenID string) (bool, error) {
	return m.ExistsFn(ctx, userID, tokenID)
}

func (m *RefreshSessionRepositoryMock) Delete(ctx context.Context, userID, tokenID string) error {
	return m.DeleteFn(ctx, userID, tokenID)
}
