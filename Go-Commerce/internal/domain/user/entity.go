package user

import (
	"time"

	"go-commerce/internal/domain/common"
)

type User struct {
	ID           string      `json:"id"`
	Email        string      `json:"email"`
	PasswordHash string      `json:"-"`
	FullName     string      `json:"full_name"`
	Role         common.Role `json:"role"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

type RefreshSession struct {
	UserID    string
	TokenID   string
	ExpiresAt time.Time
}
