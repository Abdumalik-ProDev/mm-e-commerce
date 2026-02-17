package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"go-commerce/internal/domain/order"
	"go-commerce/internal/infrastructure/db"
)

type OrderPostgres struct {
	pool *pgxpool.Pool
}

func NewOrderPostgres(pool *pgxpool.Pool) *OrderPostgres {
	return &OrderPostgres{pool: pool}
}

func (r *OrderPostgres) q(ctx context.Context) queryable {
	if tx, ok := db.TxFromContext(ctx); ok {
		return tx
	}
	return r.pool
}

func (r *OrderPostgres) Create(ctx context.Context, o *order.Order) error {
	q := `INSERT INTO orders (id,user_id,seller_id,status,total_cents,created_at,updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7)`
	if _, err := r.q(ctx).Exec(ctx, q, o.ID, o.UserID, o.SellerID, string(o.Status), o.TotalCents, o.CreatedAt, o.UpdatedAt); err != nil {
		return err
	}
	for _, it := range o.Items {
		itemQ := `INSERT INTO order_items (id,order_id,product_id,product_name,quantity,unit_price_cents,subtotal_cents) VALUES ($1,$2,$3,$4,$5,$6,$7)`
		if _, err := r.q(ctx).Exec(ctx, itemQ, it.ID, o.ID, it.ProductID, it.ProductName, it.Quantity, it.UnitPrice, it.Subtotal); err != nil {
			return err
		}
	}
	return nil
}

func (r *OrderPostgres) GetByID(ctx context.Context, id string) (*order.Order, error) {
	q := `SELECT id,user_id,seller_id,status,total_cents,created_at,updated_at FROM orders WHERE id=$1`
	var o order.Order
	var st string
	err := r.q(ctx).QueryRow(ctx, q, id).Scan(&o.ID, &o.UserID, &o.SellerID, &st, &o.TotalCents, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	o.Status = order.Status(st)
	items, err := r.listItems(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	o.Items = items
	return &o, nil
}

func (r *OrderPostgres) listItems(ctx context.Context, orderID string) ([]order.OrderItem, error) {
	rows, err := r.q(ctx).Query(ctx, `SELECT id,order_id,product_id,product_name,quantity,unit_price_cents,subtotal_cents FROM order_items WHERE order_id=$1`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]order.OrderItem, 0)
	for rows.Next() {
		var it order.OrderItem
		if err := rows.Scan(&it.ID, &it.OrderID, &it.ProductID, &it.ProductName, &it.Quantity, &it.UnitPrice, &it.Subtotal); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (r *OrderPostgres) ListByUserID(ctx context.Context, userID string, filters order.ListFilters) ([]order.Order, int, error) {
	return r.list(ctx, "user_id", userID, filters)
}

func (r *OrderPostgres) ListBySellerID(ctx context.Context, sellerID string, filters order.ListFilters) ([]order.Order, int, error) {
	return r.list(ctx, "seller_id", sellerID, filters)
}

func (r *OrderPostgres) list(ctx context.Context, byField string, byValue string, filters order.ListFilters) ([]order.Order, int, error) {
	p := filters.Pagination.Normalize()
	clauses := []string{fmt.Sprintf("%s = $1", byField)}
	args := []interface{}{byValue}
	if filters.Status != nil {
		clauses = append(clauses, "status = $2")
		args = append(args, string(*filters.Status))
	}
	where := strings.Join(clauses, " AND ")
	countQ := "SELECT COUNT(1) FROM orders WHERE " + where
	var total int
	if err := r.q(ctx).QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, p.Size, p.Offset())
	listQ := fmt.Sprintf("SELECT id,user_id,seller_id,status,total_cents,created_at,updated_at FROM orders WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d", where, len(args)-1, len(args))
	rows, err := r.q(ctx).Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	orders := make([]order.Order, 0)
	for rows.Next() {
		var o order.Order
		var st string
		if err := rows.Scan(&o.ID, &o.UserID, &o.SellerID, &st, &o.TotalCents, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, 0, err
		}
		o.Status = order.Status(st)
		items, err := r.listItems(ctx, o.ID)
		if err != nil {
			return nil, 0, err
		}
		o.Items = items
		orders = append(orders, o)
	}
	return orders, total, rows.Err()
}

func (r *OrderPostgres) UpdateStatus(ctx context.Context, orderID string, status order.Status) error {
	_, err := r.q(ctx).Exec(ctx, `UPDATE orders SET status=$2,updated_at=NOW() WHERE id=$1`, orderID, string(status))
	return err
}
