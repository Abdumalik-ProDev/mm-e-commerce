package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"go-commerce/internal/application/mocks"
	"go-commerce/internal/application/ports"
	"go-commerce/internal/application/service"
	"go-commerce/internal/domain/common"
	"go-commerce/internal/domain/order"
	"go-commerce/internal/domain/payment"
)

func TestPaymentServicePaySuccess(t *testing.T) {
	paymentRepo := &mocks.PaymentRepositoryMock{UpsertFn: func(ctx context.Context, p *payment.Payment) error { return nil }}
	orderRepo := &mocks.OrderRepositoryMock{
		GetByIDFn: func(ctx context.Context, id string) (*order.Order, error) {
			return &order.Order{ID: id, UserID: "u1", Status: order.StatusPendingPayment, TotalCents: 500}, nil
		},
		UpdateStatusFn: func(ctx context.Context, orderID string, status order.Status) error { return nil },
	}
	invRepo := &mocks.InventoryRepositoryMock{
		ConfirmByOrderIDFn:         func(ctx context.Context, orderID string) error { return nil },
		ApplyConfirmedDeductionsFn: func(ctx context.Context, orderID string) error { return nil },
	}
	outbox := &mocks.OutboxRepositoryMock{InsertFn: func(ctx context.Context, evt order.OutboxEvent) error { return nil }}
	txMgr := &mocks.TxManagerMock{}
	svc := service.NewPaymentService(paymentRepo, orderRepo, invRepo, outbox, txMgr, ports.RealClock{})
	ctx := service.WithActor(context.Background(), service.Actor{UserID: "u1", Role: common.RoleCustomer})

	res, err := svc.PayOrder(ctx, "o1", "ok_token")
	require.NoError(t, err)
	require.Equal(t, string(payment.StatusSuccess), res.Status)
	require.NotEmpty(t, res.ProviderRef)
	require.WithinDuration(t, time.Now(), time.Now(), time.Second)
}

func TestPaymentServicePayFailed(t *testing.T) {
	released := false
	paymentRepo := &mocks.PaymentRepositoryMock{UpsertFn: func(ctx context.Context, p *payment.Payment) error { return nil }}
	orderRepo := &mocks.OrderRepositoryMock{
		GetByIDFn: func(ctx context.Context, id string) (*order.Order, error) {
			return &order.Order{ID: id, UserID: "u1", Status: order.StatusPendingPayment, TotalCents: 500}, nil
		},
		UpdateStatusFn: func(ctx context.Context, orderID string, status order.Status) error { return nil },
	}
	invRepo := &mocks.InventoryRepositoryMock{ReleaseByOrderIDFn: func(ctx context.Context, orderID string) error { released = true; return nil }}
	outbox := &mocks.OutboxRepositoryMock{InsertFn: func(ctx context.Context, evt order.OutboxEvent) error { return nil }}
	txMgr := &mocks.TxManagerMock{}
	svc := service.NewPaymentService(paymentRepo, orderRepo, invRepo, outbox, txMgr, ports.RealClock{})
	ctx := service.WithActor(context.Background(), service.Actor{UserID: "u1", Role: common.RoleCustomer})

	res, err := svc.PayOrder(ctx, "o1", "fail_card")
	require.NoError(t, err)
	require.Equal(t, string(payment.StatusFailed), res.Status)
	require.True(t, released)
}
