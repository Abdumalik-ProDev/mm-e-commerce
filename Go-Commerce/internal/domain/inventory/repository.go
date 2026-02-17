package inventory

import "context"

type Repository interface {
	GetByProductID(ctx context.Context, productID string, forUpdate bool) (*Inventory, error)
	UpsertStock(ctx context.Context, productID string, stock int64) error
	Reserve(ctx context.Context, reservation *Reservation) error
	ConfirmByOrderID(ctx context.Context, orderID string) error
	ReleaseByOrderID(ctx context.Context, orderID string) error
	ApplyConfirmedDeductions(ctx context.Context, orderID string) error
}
