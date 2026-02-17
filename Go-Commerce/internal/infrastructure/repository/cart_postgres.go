package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"go-commerce/internal/domain/cart"
	"go-commerce/internal/infrastructure/db"
)

type CartPostgres struct {
	pool *pgxpool.Pool
}

func NewCartPostgres(pool *pgxpool.Pool) *CartPostgres {
	return &CartPostgres{pool: pool}
}

func (r *CartPostgres) q(ctx context.Context) queryable {
	if tx, ok := db.TxFromContext(ctx); ok {
		return tx
	}
	return r.pool
}

func (r *CartPostgres) GetOrCreateByUserID(ctx context.Context, userID string) (*cart.Cart, error) {
	c, err := r.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if c != nil {
		return c, nil
	}
	now := time.Now().UTC()
	c = &cart.Cart{ID: uuid.NewString(), UserID: userID, CreatedAt: now, UpdatedAt: now}
	_, err = r.q(ctx).Exec(ctx, `INSERT INTO carts (id,user_id,created_at,updated_at) VALUES ($1,$2,$3,$4)`, c.ID, c.UserID, c.CreatedAt, c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *CartPostgres) GetByUserID(ctx context.Context, userID string) (*cart.Cart, error) {
	var c cart.Cart
	err := r.q(ctx).QueryRow(ctx, `SELECT id,user_id,created_at,updated_at FROM carts WHERE user_id=$1`, userID).Scan(&c.ID, &c.UserID, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := r.q(ctx).Query(ctx, `SELECT id,cart_id,product_id,quantity,unit_price_cents,product_name,created_at,updated_at FROM cart_items WHERE cart_id=$1 ORDER BY created_at ASC`, c.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]cart.CartItem, 0)
	for rows.Next() {
		var it cart.CartItem
		if err := rows.Scan(&it.ID, &it.CartID, &it.ProductID, &it.Quantity, &it.UnitPrice, &it.ProductName, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	c.Items = items
	return &c, rows.Err()
}

func (r *CartPostgres) UpsertItem(ctx context.Context, cartID, productID string, quantity, unitPrice int64, productName string) error {
	q := `INSERT INTO cart_items (id,cart_id,product_id,quantity,unit_price_cents,product_name,created_at,updated_at)
	VALUES ($1,$2,$3,$4,$5,$6,NOW(),NOW())
	ON CONFLICT (cart_id,product_id)
	DO UPDATE SET quantity=EXCLUDED.quantity, unit_price_cents=EXCLUDED.unit_price_cents, product_name=EXCLUDED.product_name, updated_at=NOW()`
	_, err := r.q(ctx).Exec(ctx, q, uuid.NewString(), cartID, productID, quantity, unitPrice, productName)
	return err
}

func (r *CartPostgres) UpdateItemQuantity(ctx context.Context, itemID string, quantity int64) error {
	_, err := r.q(ctx).Exec(ctx, `UPDATE cart_items SET quantity=$2,updated_at=NOW() WHERE id=$1`, itemID, quantity)
	return err
}

func (r *CartPostgres) DeleteItem(ctx context.Context, itemID string) error {
	_, err := r.q(ctx).Exec(ctx, `DELETE FROM cart_items WHERE id=$1`, itemID)
	return err
}

func (r *CartPostgres) Clear(ctx context.Context, cartID string) error {
	_, err := r.q(ctx).Exec(ctx, `DELETE FROM cart_items WHERE cart_id=$1`, cartID)
	return err
}
