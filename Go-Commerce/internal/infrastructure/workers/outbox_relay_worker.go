package workers

import (
	"context"
	"log/slog"
	"time"

	"go-commerce/internal/application/ports"
	"go-commerce/internal/domain/order"
)

const OrderEventsChannel = "orders.events.v1"

type OutboxRelayWorker struct {
	logger       *slog.Logger
	outboxRepo   order.OutboxRepository
	pubsub       ports.PubSub
	pollInterval time.Duration
	batchSize    int
}

func NewOutboxRelayWorker(logger *slog.Logger, outboxRepo order.OutboxRepository, pubsub ports.PubSub, pollInterval time.Duration, batchSize int) *OutboxRelayWorker {
	return &OutboxRelayWorker{logger: logger, outboxRepo: outboxRepo, pubsub: pubsub, pollInterval: pollInterval, batchSize: batchSize}
}

func (w *OutboxRelayWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("outbox relay worker stopped")
			return
		case <-ticker.C:
			w.flush(ctx)
		}
	}
}

func (w *OutboxRelayWorker) flush(ctx context.Context) {
	events, err := w.outboxRepo.LockPending(ctx, w.batchSize)
	if err != nil {
		w.logger.Error("failed to lock outbox events", "error", err)
		return
	}
	for _, evt := range events {
		if err := w.pubsub.Publish(ctx, OrderEventsChannel, evt.Payload); err != nil {
			w.logger.Error("failed to publish outbox event", "event_id", evt.ID, "error", err)
			_ = w.outboxRepo.MarkFailedAttempt(ctx, evt.ID)
			continue
		}
		if err := w.outboxRepo.MarkDispatched(ctx, evt.ID); err != nil {
			w.logger.Error("failed to mark outbox event dispatched", "event_id", evt.ID, "error", err)
		}
	}
}
