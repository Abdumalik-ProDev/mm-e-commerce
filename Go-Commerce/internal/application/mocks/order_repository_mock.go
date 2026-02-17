package mocks

import (
	"context"

	"go-commerce/internal/domain/order"
)

type OrderRepositoryMock struct {
	CreateFn         func(ctx context.Context, o *order.Order) error
	GetByIDFn        func(ctx context.Context, id string) (*order.Order, error)
	ListByUserIDFn   func(ctx context.Context, userID string, filters order.ListFilters) ([]order.Order, int, error)
	ListBySellerIDFn func(ctx context.Context, sellerID string, filters order.ListFilters) ([]order.Order, int, error)
	UpdateStatusFn   func(ctx context.Context, orderID string, status order.Status) error
}

func (m *OrderRepositoryMock) Create(ctx context.Context, o *order.Order) error {
	return m.CreateFn(ctx, o)
}

func (m *OrderRepositoryMock) GetByID(ctx context.Context, id string) (*order.Order, error) {
	return m.GetByIDFn(ctx, id)
}

func (m *OrderRepositoryMock) ListByUserID(ctx context.Context, userID string, filters order.ListFilters) ([]order.Order, int, error) {
	return m.ListByUserIDFn(ctx, userID, filters)
}

func (m *OrderRepositoryMock) ListBySellerID(ctx context.Context, sellerID string, filters order.ListFilters) ([]order.Order, int, error) {
	return m.ListBySellerIDFn(ctx, sellerID, filters)
}

func (m *OrderRepositoryMock) UpdateStatus(ctx context.Context, orderID string, status order.Status) error {
	return m.UpdateStatusFn(ctx, orderID, status)
}

type OutboxRepositoryMock struct {
	InsertFn            func(ctx context.Context, evt order.OutboxEvent) error
	LockPendingFn       func(ctx context.Context, limit int) ([]order.OutboxEvent, error)
	MarkDispatchedFn    func(ctx context.Context, id string) error
	MarkFailedAttemptFn func(ctx context.Context, id string) error
}

func (m *OutboxRepositoryMock) Insert(ctx context.Context, evt order.OutboxEvent) error {
	return m.InsertFn(ctx, evt)
}

func (m *OutboxRepositoryMock) LockPending(ctx context.Context, limit int) ([]order.OutboxEvent, error) {
	return m.LockPendingFn(ctx, limit)
}

func (m *OutboxRepositoryMock) MarkDispatched(ctx context.Context, id string) error {
	return m.MarkDispatchedFn(ctx, id)
}

func (m *OutboxRepositoryMock) MarkFailedAttempt(ctx context.Context, id string) error {
	return m.MarkFailedAttemptFn(ctx, id)
}
