package mocks

import (
	"context"

	"go-commerce/internal/domain/inventory"
)

type InventoryRepositoryMock struct {
	GetByProductIDFn           func(ctx context.Context, productID string, forUpdate bool) (*inventory.Inventory, error)
	UpsertStockFn              func(ctx context.Context, productID string, stock int64) error
	ReserveFn                  func(ctx context.Context, reservation *inventory.Reservation) error
	ConfirmByOrderIDFn         func(ctx context.Context, orderID string) error
	ReleaseByOrderIDFn         func(ctx context.Context, orderID string) error
	ApplyConfirmedDeductionsFn func(ctx context.Context, orderID string) error
}

func (m *InventoryRepositoryMock) GetByProductID(ctx context.Context, productID string, forUpdate bool) (*inventory.Inventory, error) {
	return m.GetByProductIDFn(ctx, productID, forUpdate)
}

func (m *InventoryRepositoryMock) UpsertStock(ctx context.Context, productID string, stock int64) error {
	return m.UpsertStockFn(ctx, productID, stock)
}

func (m *InventoryRepositoryMock) Reserve(ctx context.Context, reservation *inventory.Reservation) error {
	return m.ReserveFn(ctx, reservation)
}

func (m *InventoryRepositoryMock) ConfirmByOrderID(ctx context.Context, orderID string) error {
	return m.ConfirmByOrderIDFn(ctx, orderID)
}

func (m *InventoryRepositoryMock) ReleaseByOrderID(ctx context.Context, orderID string) error {
	return m.ReleaseByOrderIDFn(ctx, orderID)
}

func (m *InventoryRepositoryMock) ApplyConfirmedDeductions(ctx context.Context, orderID string) error {
	return m.ApplyConfirmedDeductionsFn(ctx, orderID)
}
