package ports

import "context"

type PasswordHasher interface {
	Hash(ctx context.Context, raw string) (string, error)
	Compare(ctx context.Context, hash, raw string) error
}
