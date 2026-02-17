package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"go-commerce/internal/domain/user"
)

type RefreshSessionRedis struct {
	client *redis.Client
}

func NewRefreshSessionRedis(client *redis.Client) *RefreshSessionRedis {
	return &RefreshSessionRedis{client: client}
}

func (r *RefreshSessionRedis) key(userID, tokenID string) string {
	return fmt.Sprintf("refresh:%s:%s", userID, tokenID)
}

func (r *RefreshSessionRedis) Save(ctx context.Context, session user.RefreshSession) error {
	ttl := time.Until(session.ExpiresAt)
	if ttl <= 0 {
		ttl = time.Minute
	}
	return r.client.Set(ctx, r.key(session.UserID, session.TokenID), "1", ttl).Err()
}

func (r *RefreshSessionRedis) Exists(ctx context.Context, userID, tokenID string) (bool, error) {
	n, err := r.client.Exists(ctx, r.key(userID, tokenID)).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *RefreshSessionRedis) Delete(ctx context.Context, userID, tokenID string) error {
	return r.client.Del(ctx, r.key(userID, tokenID)).Err()
}
