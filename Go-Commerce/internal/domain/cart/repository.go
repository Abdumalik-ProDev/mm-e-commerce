package cart

import "context"

type Repository interface {
	GetOrCreateByUserID(ctx context.Context, userID string) (*Cart, error)
	GetByUserID(ctx context.Context, userID string) (*Cart, error)
	UpsertItem(ctx context.Context, cartID, productID string, quantity, unitPrice int64, productName string) error
	UpdateItemQuantity(ctx context.Context, itemID string, quantity int64) error
	DeleteItem(ctx context.Context, itemID string) error
	Clear(ctx context.Context, cartID string) error
}
