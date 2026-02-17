package security

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"go-commerce/internal/application/ports"
	"go-commerce/internal/domain/common"
)

type JWTManager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewJWTManager(secret string, accessTTL, refreshTTL time.Duration) *JWTManager {
	return &JWTManager{secret: []byte(secret), accessTTL: accessTTL, refreshTTL: refreshTTL}
}

func (j *JWTManager) GenerateAccessToken(_ context.Context, userID string, role common.Role) (string, time.Time, error) {
	exp := time.Now().UTC().Add(j.accessTTL)
	claims := jwt.MapClaims{
		"sub":  userID,
		"role": string(role),
		"exp":  exp.Unix(),
		"typ":  "access",
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString(j.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, exp, nil
}

func (j *JWTManager) GenerateRefreshToken(_ context.Context, userID string, role common.Role) (string, string, time.Time, error) {
	tokenID := uuid.NewString()
	exp := time.Now().UTC().Add(j.refreshTTL)
	claims := jwt.MapClaims{
		"sub":  userID,
		"role": string(role),
		"jti":  tokenID,
		"exp":  exp.Unix(),
		"typ":  "refresh",
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString(j.secret)
	if err != nil {
		return "", "", time.Time{}, err
	}
	return signed, tokenID, exp, nil
}

func (j *JWTManager) ParseToken(token string) (*ports.TokenClaims, error) {
	parsed, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return j.secret, nil
	})
	if err != nil || !parsed.Valid {
		return nil, fmt.Errorf("invalid token: %w", err)
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid claims")
	}
	sub, _ := claims["sub"].(string)
	roleStr, _ := claims["role"].(string)
	jti, _ := claims["jti"].(string)
	expVal, ok := claims["exp"].(float64)
	if !ok {
		return nil, fmt.Errorf("missing exp")
	}
	return &ports.TokenClaims{
		UserID:  sub,
		Role:    common.Role(roleStr),
		TokenID: jti,
		Expiry:  time.Unix(int64(expVal), 0).UTC(),
	}, nil
}
