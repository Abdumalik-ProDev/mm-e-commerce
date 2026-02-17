package order

import (
	"context"

	"go-commerce/internal/domain/common"
)

type ListFilters struct {
	Pagination common.Pagination
	Status     *Status
	SellerID   string
}

type Repository interface {
	Create(ctx context.Context, o *Order) error
	GetByID(ctx context.Context, id string) (*Order, error)
	ListByUserID(ctx context.Context, userID string, filters ListFilters) ([]Order, int, error)
	ListBySellerID(ctx context.Context, sellerID string, filters ListFilters) ([]Order, int, error)
	UpdateStatus(ctx context.Context, orderID string, status Status) error
}

type OutboxEvent struct {
	ID           string
	AggregateID  string
	Type         string
	Payload      []byte
	OccurredAt   int64
	DispatchedAt *int64
	Attempts     int
}

type OutboxRepository interface {
	Insert(ctx context.Context, evt OutboxEvent) error
	LockPending(ctx context.Context, limit int) ([]OutboxEvent, error)
	MarkDispatched(ctx context.Context, id string) error
	MarkFailedAttempt(ctx context.Context, id string) error
}
