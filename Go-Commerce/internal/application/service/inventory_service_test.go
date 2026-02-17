package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"go-commerce/internal/application/mocks"
	"go-commerce/internal/application/service"
	"go-commerce/internal/domain/common"
	"go-commerce/internal/domain/product"
)

func TestInventoryServiceSellerCannotUpdateOthers(t *testing.T) {
	invRepo := &mocks.InventoryRepositoryMock{}
	productRepo := &mocks.ProductRepositoryMock{GetByIDFn: func(ctx context.Context, id string) (*product.Product, error) {
		return &product.Product{ID: id, SellerID: "other-seller"}, nil
	}}
	svc := service.NewInventoryService(invRepo, productRepo)
	ctx := service.WithActor(context.Background(), service.Actor{UserID: "seller-1", Role: common.RoleSeller})

	err := svc.UpdateStock(ctx, "p1", 10)
	require.Error(t, err)
	require.True(t, common.IsAppError(err, common.CodeForbidden))
}

func TestInventoryServiceAdminUpdateSuccess(t *testing.T) {
	updated := false
	invRepo := &mocks.InventoryRepositoryMock{UpsertStockFn: func(ctx context.Context, productID string, stock int64) error {
		updated = true
		return nil
	}}
	productRepo := &mocks.ProductRepositoryMock{GetByIDFn: func(ctx context.Context, id string) (*product.Product, error) {
		return &product.Product{ID: id, SellerID: "seller-1"}, nil
	}}
	svc := service.NewInventoryService(invRepo, productRepo)
	ctx := service.WithActor(context.Background(), service.Actor{UserID: "admin-1", Role: common.RoleAdmin})

	err := svc.UpdateStock(ctx, "p1", 10)
	require.NoError(t, err)
	require.True(t, updated)
}
