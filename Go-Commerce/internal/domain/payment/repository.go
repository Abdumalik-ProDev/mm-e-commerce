package payment

import "context"

type Repository interface {
	Upsert(ctx context.Context, p *Payment) error
	GetByOrderID(ctx context.Context, orderID string) (*Payment, error)
}
