package ports

import (
	"context"
	"time"

	"go-commerce/internal/domain/common"
)

type TokenClaims struct {
	UserID  string
	Role    common.Role
	TokenID string
	Expiry  time.Time
}

type TokenManager interface {
	GenerateAccessToken(ctx context.Context, userID string, role common.Role) (token string, exp time.Time, err error)
	GenerateRefreshToken(ctx context.Context, userID string, role common.Role) (token string, tokenID string, exp time.Time, err error)
	ParseToken(token string) (*TokenClaims, error)
}
