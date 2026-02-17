package user

import (
	"context"

	"go-commerce/internal/domain/common"
)

type Repository interface {
	Create(ctx context.Context, u *User) error
	GetByID(ctx context.Context, id string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	UpdateProfile(ctx context.Context, id, fullName string) error
	List(ctx context.Context, pagination common.Pagination, role *common.Role) ([]User, int, error)
}
