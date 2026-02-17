package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"go-commerce/internal/domain/payment"
	"go-commerce/internal/infrastructure/db"
)

type PaymentPostgres struct {
	pool *pgxpool.Pool
}

func NewPaymentPostgres(pool *pgxpool.Pool) *PaymentPostgres {
	return &PaymentPostgres{pool: pool}
}

func (r *PaymentPostgres) q(ctx context.Context) queryable {
	if tx, ok := db.TxFromContext(ctx); ok {
		return tx
	}
	return r.pool
}

func (r *PaymentPostgres) Upsert(ctx context.Context, p *payment.Payment) error {
	q := `INSERT INTO payments (id,order_id,amount_cents,status,provider_ref,failure_reason,created_at,updated_at)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	ON CONFLICT (order_id)
	DO UPDATE SET amount_cents=EXCLUDED.amount_cents,status=EXCLUDED.status,provider_ref=EXCLUDED.provider_ref,failure_reason=EXCLUDED.failure_reason,updated_at=EXCLUDED.updated_at`
	_, err := r.q(ctx).Exec(ctx, q, p.ID, p.OrderID, p.AmountCents, string(p.Status), p.ProviderRef, p.FailureReason, p.CreatedAt, p.UpdatedAt)
	return err
}

func (r *PaymentPostgres) GetByOrderID(ctx context.Context, orderID string) (*payment.Payment, error) {
	q := `SELECT id,order_id,amount_cents,status,provider_ref,failure_reason,created_at,updated_at FROM payments WHERE order_id=$1`
	var p payment.Payment
	var st string
	err := r.q(ctx).QueryRow(ctx, q, orderID).Scan(&p.ID, &p.OrderID, &p.AmountCents, &st, &p.ProviderRef, &p.FailureReason, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.Status = payment.Status(st)
	return &p, nil
}
