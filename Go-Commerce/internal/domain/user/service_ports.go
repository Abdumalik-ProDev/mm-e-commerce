package user

import "context"

type RefreshSessionRepository interface {
	Save(ctx context.Context, session RefreshSession) error
	Exists(ctx context.Context, userID, tokenID string) (bool, error)
	Delete(ctx context.Context, userID, tokenID string) error
}
