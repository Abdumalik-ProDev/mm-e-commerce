package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"go-commerce/internal/application/dto"
	"go-commerce/internal/application/mocks"
	"go-commerce/internal/application/service"
	"go-commerce/internal/domain/cart"
	"go-commerce/internal/domain/common"
	"go-commerce/internal/domain/product"
)

func TestCartServiceAddItemInactiveProduct(t *testing.T) {
	cartRepo := &mocks.CartRepositoryMock{}
	productRepo := &mocks.ProductRepositoryMock{GetByIDFn: func(ctx context.Context, id string) (*product.Product, error) {
		return &product.Product{ID: id, Active: false}, nil
	}}
	svc := service.NewCartService(cartRepo, productRepo)
	ctx := service.WithActor(context.Background(), service.Actor{UserID: "u1", Role: common.RoleCustomer})

	err := svc.AddItem(ctx, dto.AddCartItemRequest{ProductID: "p1", Quantity: 1})
	require.Error(t, err)
	require.True(t, common.IsAppError(err, common.CodeNotFound))
}

func TestCartServiceGetTotals(t *testing.T) {
	cartRepo := &mocks.CartRepositoryMock{GetOrCreateByUserIDFn: func(ctx context.Context, userID string) (*cart.Cart, error) {
		return &cart.Cart{ID: "c1", UserID: userID, Items: []cart.CartItem{{ID: "i1", ProductID: "p", Quantity: 2, UnitPrice: 500, ProductName: "A"}}}, nil
	}}
	productRepo := &mocks.ProductRepositoryMock{}
	svc := service.NewCartService(cartRepo, productRepo)
	ctx := service.WithActor(context.Background(), service.Actor{UserID: "u1", Role: common.RoleCustomer})

	res, err := svc.Get(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(1000), res.TotalCents)
}
