package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"go-commerce/internal/domain/inventory"
	"go-commerce/internal/infrastructure/db"
)

type InventoryPostgres struct {
	pool *pgxpool.Pool
}

func NewInventoryPostgres(pool *pgxpool.Pool) *InventoryPostgres {
	return &InventoryPostgres{pool: pool}
}

func (r *InventoryPostgres) q(ctx context.Context) queryable {
	if tx, ok := db.TxFromContext(ctx); ok {
		return tx
	}
	return r.pool
}

func (r *InventoryPostgres) GetByProductID(ctx context.Context, productID string, forUpdate bool) (*inventory.Inventory, error) {
	q := `SELECT product_id,stock,reserved,updated_at FROM inventory WHERE product_id=$1`
	if forUpdate {
		q += ` FOR UPDATE`
	}
	var i inventory.Inventory
	err := r.q(ctx).QueryRow(ctx, q, productID).Scan(&i.ProductID, &i.Stock, &i.Reserved, &i.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (r *InventoryPostgres) UpsertStock(ctx context.Context, productID string, stock int64) error {
	q := `INSERT INTO inventory (product_id,stock,reserved,updated_at)
	VALUES ($1,$2,0,NOW())
	ON CONFLICT (product_id)
	DO UPDATE SET stock=EXCLUDED.stock, updated_at=NOW()`
	_, err := r.q(ctx).Exec(ctx, q, productID, stock)
	return err
}

func (r *InventoryPostgres) Reserve(ctx context.Context, reservation *inventory.Reservation) error {
	q := `INSERT INTO inventory_reservations (id,order_id,product_id,quantity,status,created_at,updated_at)
	VALUES ($1,$2,$3,$4,$5,$6,$7)`
	if _, err := r.q(ctx).Exec(ctx, q, reservation.ID, reservation.OrderID, reservation.ProductID, reservation.Quantity, reservation.Status, reservation.CreatedAt, reservation.UpdatedAt); err != nil {
		return err
	}
	_, err := r.q(ctx).Exec(ctx, `UPDATE inventory SET reserved = reserved + $2, updated_at=NOW() WHERE product_id=$1`, reservation.ProductID, reservation.Quantity)
	return err
}

func (r *InventoryPostgres) ConfirmByOrderID(ctx context.Context, orderID string) error {
	_, err := r.q(ctx).Exec(ctx, `UPDATE inventory_reservations SET status=$2, updated_at=NOW() WHERE order_id=$1 AND status=$3`, orderID, inventory.ReservationConfirmed, inventory.ReservationPending)
	return err
}

func (r *InventoryPostgres) ReleaseByOrderID(ctx context.Context, orderID string) error {
	rows, err := r.q(ctx).Query(ctx, `SELECT product_id, quantity FROM inventory_reservations WHERE order_id=$1 AND status=$2`, orderID, inventory.ReservationPending)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var productID string
		var quantity int64
		if err := rows.Scan(&productID, &quantity); err != nil {
			return err
		}
		if _, err := r.q(ctx).Exec(ctx, `UPDATE inventory SET reserved = GREATEST(reserved - $2, 0), updated_at=NOW() WHERE product_id=$1`, productID, quantity); err != nil {
			return err
		}
	}
	if rows.Err() != nil {
		return rows.Err()
	}
	_, err = r.q(ctx).Exec(ctx, `UPDATE inventory_reservations SET status=$2, updated_at=NOW() WHERE order_id=$1 AND status=$3`, orderID, inventory.ReservationReleased, inventory.ReservationPending)
	return err
}

func (r *InventoryPostgres) ApplyConfirmedDeductions(ctx context.Context, orderID string) error {
	rows, err := r.q(ctx).Query(ctx, `SELECT product_id, quantity FROM inventory_reservations WHERE order_id=$1 AND status=$2`, orderID, inventory.ReservationConfirmed)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var productID string
		var quantity int64
		if err := rows.Scan(&productID, &quantity); err != nil {
			return err
		}
		if _, err := r.q(ctx).Exec(ctx, `UPDATE inventory SET stock = stock - $2, reserved = GREATEST(reserved - $2,0), updated_at=NOW() WHERE product_id=$1`, productID, quantity); err != nil {
			return err
		}
	}
	return rows.Err()
}
