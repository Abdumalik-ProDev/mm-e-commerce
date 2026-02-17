package service

import (
	"context"

	"go-commerce/internal/domain/common"
)

type Actor struct {
	UserID string
	Role   common.Role
}

type actorKey struct{}

func WithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, actor)
}

func ActorFromContext(ctx context.Context) (Actor, bool) {
	actor, ok := ctx.Value(actorKey{}).(Actor)
	return actor, ok
}

func MustActor(ctx context.Context) (Actor, error) {
	actor, ok := ActorFromContext(ctx)
	if !ok {
		return Actor{}, common.NewAppError(common.CodeUnauthenticated, "authentication required", nil)
	}
	return actor, nil
}
