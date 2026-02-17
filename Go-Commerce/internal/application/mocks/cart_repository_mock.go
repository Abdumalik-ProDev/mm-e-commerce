package mocks

import (
	"context"

	"go-commerce/internal/domain/cart"
)

type CartRepositoryMock struct {
	GetOrCreateByUserIDFn func(ctx context.Context, userID string) (*cart.Cart, error)
	GetByUserIDFn         func(ctx context.Context, userID string) (*cart.Cart, error)
	UpsertItemFn          func(ctx context.Context, cartID, productID string, quantity, unitPrice int64, productName string) error
	UpdateItemQuantityFn  func(ctx context.Context, itemID string, quantity int64) error
	DeleteItemFn          func(ctx context.Context, itemID string) error
	ClearFn               func(ctx context.Context, cartID string) error
}

func (m *CartRepositoryMock) GetOrCreateByUserID(ctx context.Context, userID string) (*cart.Cart, error) {
	return m.GetOrCreateByUserIDFn(ctx, userID)
}

func (m *CartRepositoryMock) GetByUserID(ctx context.Context, userID string) (*cart.Cart, error) {
	return m.GetByUserIDFn(ctx, userID)
}

func (m *CartRepositoryMock) UpsertItem(ctx context.Context, cartID, productID string, quantity, unitPrice int64, productName string) error {
	return m.UpsertItemFn(ctx, cartID, productID, quantity, unitPrice, productName)
}

func (m *CartRepositoryMock) UpdateItemQuantity(ctx context.Context, itemID string, quantity int64) error {
	return m.UpdateItemQuantityFn(ctx, itemID, quantity)
}

func (m *CartRepositoryMock) DeleteItem(ctx context.Context, itemID string) error {
	return m.DeleteItemFn(ctx, itemID)
}

func (m *CartRepositoryMock) Clear(ctx context.Context, cartID string) error {
	return m.ClearFn(ctx, cartID)
}
