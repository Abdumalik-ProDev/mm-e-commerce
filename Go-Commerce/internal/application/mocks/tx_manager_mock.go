package mocks

import "context"

type TxManagerMock struct {
	WithinTransactionFn func(ctx context.Context, fn func(ctx context.Context) error) error
}

func (m *TxManagerMock) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if m.WithinTransactionFn != nil {
		return m.WithinTransactionFn(ctx, fn)
	}
	return fn(ctx)
}
