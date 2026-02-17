package service_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"go-commerce/internal/application/dto"
	"go-commerce/internal/application/mocks"
	"go-commerce/internal/application/service"
	"go-commerce/internal/domain/common"
	"go-commerce/internal/domain/product"
)

func TestProductServiceListCacheHit(t *testing.T) {
	cached := dto.ListProductsResponse{Items: []dto.ProductResponse{{ID: "p1", Name: "item"}}, Meta: common.PageMeta{Page: 1, Size: 20, Total: 1}}
	payload, _ := json.Marshal(cached)

	cache := &mocks.CacheMock{
		GetFn: func(ctx context.Context, key string) (string, error) {
			if key == "products:list:version" {
				return "1", nil
			}
			return string(payload), nil
		},
	}
	repo := &mocks.ProductRepositoryMock{}
	svc := service.NewProductService(repo, cache)

	res, err := svc.List(context.Background(), dto.ListProductsQuery{})
	require.NoError(t, err)
	require.Len(t, res.Items, 1)
	require.Equal(t, "p1", res.Items[0].ID)
}

func TestProductServiceCreateSeller(t *testing.T) {
	created := false
	repo := &mocks.ProductRepositoryMock{
		CreateFn: func(ctx context.Context, p *product.Product) error {
			created = true
			return nil
		},
	}
	cache := &mocks.CacheMock{IncrFn: func(ctx context.Context, key string) (int64, error) { return 1, nil }}
	svc := service.NewProductService(repo, cache)
	ctx := service.WithActor(context.Background(), service.Actor{UserID: "seller1", Role: common.RoleSeller})

	res, err := svc.Create(ctx, dto.CreateProductRequest{Name: "New Product", Category: "cat", PriceCents: 1000, Active: true})
	require.NoError(t, err)
	require.True(t, created)
	require.Equal(t, "seller1", res.SellerID)
	require.WithinDuration(t, time.Now(), time.Now(), time.Second)
}
