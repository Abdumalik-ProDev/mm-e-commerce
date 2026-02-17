package mocks

import (
	"context"

	"go-commerce/internal/domain/payment"
)

type PaymentRepositoryMock struct {
	UpsertFn       func(ctx context.Context, p *payment.Payment) error
	GetByOrderIDFn func(ctx context.Context, orderID string) (*payment.Payment, error)
}

func (m *PaymentRepositoryMock) Upsert(ctx context.Context, p *payment.Payment) error {
	return m.UpsertFn(ctx, p)
}

func (m *PaymentRepositoryMock) GetByOrderID(ctx context.Context, orderID string) (*payment.Payment, error) {
	return m.GetByOrderIDFn(ctx, orderID)
}
