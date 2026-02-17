package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"go-commerce/internal/application/dto"
	"go-commerce/internal/application/mocks"
	"go-commerce/internal/application/ports"
	"go-commerce/internal/application/service"
	"go-commerce/internal/domain/common"
	"go-commerce/internal/domain/user"
)

type passwordHasherStub struct {
	hashFn    func(ctx context.Context, raw string) (string, error)
	compareFn func(ctx context.Context, hash, raw string) error
}

func (s passwordHasherStub) Hash(ctx context.Context, raw string) (string, error) {
	return s.hashFn(ctx, raw)
}

func (s passwordHasherStub) Compare(ctx context.Context, hash, raw string) error {
	return s.compareFn(ctx, hash, raw)
}

type tokenManagerStub struct {
	generateAccessFn  func(ctx context.Context, userID string, role common.Role) (string, time.Time, error)
	generateRefreshFn func(ctx context.Context, userID string, role common.Role) (string, string, time.Time, error)
	parseFn           func(token string) (*ports.TokenClaims, error)
}

func (s tokenManagerStub) GenerateAccessToken(ctx context.Context, userID string, role common.Role) (string, time.Time, error) {
	return s.generateAccessFn(ctx, userID, role)
}

func (s tokenManagerStub) GenerateRefreshToken(ctx context.Context, userID string, role common.Role) (string, string, time.Time, error) {
	return s.generateRefreshFn(ctx, userID, role)
}

func (s tokenManagerStub) ParseToken(token string) (*ports.TokenClaims, error) {
	return s.parseFn(token)
}

func TestAuthServiceLoginSuccess(t *testing.T) {
	userRepo := &mocks.UserRepositoryMock{
		GetByEmailFn: func(ctx context.Context, email string) (*user.User, error) {
			return &user.User{ID: "u1", Email: email, PasswordHash: "hash", Role: common.RoleCustomer}, nil
		},
	}
	sessions := &mocks.RefreshSessionRepositoryMock{
		SaveFn: func(ctx context.Context, session user.RefreshSession) error { return nil },
	}
	authSvc := service.NewAuthService(
		userRepo,
		sessions,
		passwordHasherStub{compareFn: func(ctx context.Context, hash, raw string) error { return nil }},
		tokenManagerStub{
			generateAccessFn: func(ctx context.Context, userID string, role common.Role) (string, time.Time, error) {
				return "access", time.Now().Add(time.Hour), nil
			},
			generateRefreshFn: func(ctx context.Context, userID string, role common.Role) (string, string, time.Time, error) {
				return "refresh", "jti-1", time.Now().Add(24 * time.Hour), nil
			},
		},
	)

	res, err := authSvc.Login(context.Background(), dto.LoginRequest{Email: "a@b.com", Password: "secret123"})
	require.NoError(t, err)
	require.Equal(t, "access", res.AccessToken)
	require.Equal(t, "refresh", res.RefreshToken)
}

func TestAuthServiceRefreshRevoked(t *testing.T) {
	userRepo := &mocks.UserRepositoryMock{
		GetByIDFn: func(ctx context.Context, id string) (*user.User, error) {
			return &user.User{ID: id, Role: common.RoleCustomer}, nil
		},
	}
	sessions := &mocks.RefreshSessionRepositoryMock{
		ExistsFn: func(ctx context.Context, userID, tokenID string) (bool, error) { return false, nil },
	}
	authSvc := service.NewAuthService(
		userRepo,
		sessions,
		passwordHasherStub{},
		tokenManagerStub{
			parseFn: func(token string) (*ports.TokenClaims, error) {
				return &ports.TokenClaims{UserID: "u1", TokenID: "jti"}, nil
			},
		},
	)

	_, err := authSvc.Refresh(context.Background(), dto.RefreshRequest{RefreshToken: "token"})
	require.Error(t, err)
	require.True(t, common.IsAppError(err, common.CodeUnauthorized))
}
