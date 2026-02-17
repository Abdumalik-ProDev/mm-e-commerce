package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"go-commerce/internal/domain/order"
	"go-commerce/internal/infrastructure/db"
)

type OutboxPostgres struct {
	pool *pgxpool.Pool
}

func NewOutboxPostgres(pool *pgxpool.Pool) *OutboxPostgres {
	return &OutboxPostgres{pool: pool}
}

func (r *OutboxPostgres) q(ctx context.Context) queryable {
	if tx, ok := db.TxFromContext(ctx); ok {
		return tx
	}
	return r.pool
}

func (r *OutboxPostgres) Insert(ctx context.Context, evt order.OutboxEvent) error {
	q := `INSERT INTO outbox_events (id,aggregate_id,event_type,payload,occurred_at,attempts)
	VALUES ($1,$2,$3,$4,TO_TIMESTAMP($5),$6)`
	_, err := r.q(ctx).Exec(ctx, q, evt.ID, evt.AggregateID, evt.Type, evt.Payload, evt.OccurredAt, evt.Attempts)
	return err
}

func (r *OutboxPostgres) LockPending(ctx context.Context, limit int) ([]order.OutboxEvent, error) {
	q := `SELECT id,aggregate_id,event_type,payload,EXTRACT(EPOCH FROM occurred_at)::bigint,dispatched_at,attempts
	FROM outbox_events
	WHERE dispatched_at IS NULL AND attempts < 10
	ORDER BY occurred_at ASC
	FOR UPDATE SKIP LOCKED
	LIMIT $1`
	rows, err := r.q(ctx).Query(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]order.OutboxEvent, 0)
	for rows.Next() {
		var e order.OutboxEvent
		if err := rows.Scan(&e.ID, &e.AggregateID, &e.Type, &e.Payload, &e.OccurredAt, &e.DispatchedAt, &e.Attempts); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *OutboxPostgres) MarkDispatched(ctx context.Context, id string) error {
	_, err := r.q(ctx).Exec(ctx, `UPDATE outbox_events SET dispatched_at=NOW() WHERE id=$1`, id)
	return err
}

func (r *OutboxPostgres) MarkFailedAttempt(ctx context.Context, id string) error {
	_, err := r.q(ctx).Exec(ctx, `UPDATE outbox_events SET attempts=attempts+1 WHERE id=$1`, id)
	return err
}
