package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"go-commerce/internal/application/dto"
	"go-commerce/internal/application/mocks"
	"go-commerce/internal/application/ports"
	"go-commerce/internal/application/service"
	"go-commerce/internal/domain/cart"
	"go-commerce/internal/domain/common"
	"go-commerce/internal/domain/inventory"
	"go-commerce/internal/domain/order"
)

func TestOrderServiceCheckoutInsufficientStock(t *testing.T) {
	cartRepo := &mocks.CartRepositoryMock{GetOrCreateByUserIDFn: func(ctx context.Context, userID string) (*cart.Cart, error) {
		return &cart.Cart{ID: "c1", UserID: userID, Items: []cart.CartItem{{ProductID: "p1", Quantity: 10, UnitPrice: 100, ProductName: "item"}}}, nil
	}}
	invRepo := &mocks.InventoryRepositoryMock{GetByProductIDFn: func(ctx context.Context, productID string, forUpdate bool) (*inventory.Inventory, error) {
		return &inventory.Inventory{ProductID: productID, Stock: 5, Reserved: 0}, nil
	}}
	orderRepo := &mocks.OrderRepositoryMock{}
	outbox := &mocks.OutboxRepositoryMock{}
	txMgr := &mocks.TxManagerMock{}
	svc := service.NewOrderService(orderRepo, cartRepo, invRepo, outbox, txMgr, ports.RealClock{})
	ctx := service.WithActor(context.Background(), service.Actor{UserID: "u1", Role: common.RoleCustomer})

	_, err := svc.Checkout(ctx, dto.CheckoutRequest{}, "async", nil)
	require.Error(t, err)
	require.True(t, common.IsAppError(err, common.CodeConflict))
}

func TestOrderServiceCheckoutSuccess(t *testing.T) {
	created := false
	insertedOutbox := false
	cartRepo := &mocks.CartRepositoryMock{
		GetOrCreateByUserIDFn: func(ctx context.Context, userID string) (*cart.Cart, error) {
			return &cart.Cart{ID: "c1", UserID: userID, Items: []cart.CartItem{{ProductID: "p1", Quantity: 2, UnitPrice: 300, ProductName: "item"}}}, nil
		},
		ClearFn: func(ctx context.Context, cartID string) error { return nil },
	}
	invRepo := &mocks.InventoryRepositoryMock{
		GetByProductIDFn: func(ctx context.Context, productID string, forUpdate bool) (*inventory.Inventory, error) {
			return &inventory.Inventory{ProductID: productID, Stock: 100, Reserved: 0, UpdatedAt: time.Now()}, nil
		},
		ReserveFn: func(ctx context.Context, reservation *inventory.Reservation) error { return nil },
	}
	orderRepo := &mocks.OrderRepositoryMock{CreateFn: func(ctx context.Context, o *order.Order) error { created = true; return nil }}
	outbox := &mocks.OutboxRepositoryMock{InsertFn: func(ctx context.Context, evt order.OutboxEvent) error { insertedOutbox = true; return nil }}
	txMgr := &mocks.TxManagerMock{}
	svc := service.NewOrderService(orderRepo, cartRepo, invRepo, outbox, txMgr, ports.RealClock{})
	ctx := service.WithActor(context.Background(), service.Actor{UserID: "u1", Role: common.RoleCustomer})

	res, err := svc.Checkout(ctx, dto.CheckoutRequest{}, "async", nil)
	require.NoError(t, err)
	require.True(t, created)
	require.True(t, insertedOutbox)
	require.Equal(t, int64(600), res.TotalCents)
}
