package workers

import (
	"context"
	"encoding/json"
	"log/slog"

	"go-commerce/internal/application/service"
	"go-commerce/internal/domain/order"
)

type PaymentEventWorker struct {
	logger         *slog.Logger
	paymentService service.PaymentService
	paymentToken   string
}

func NewPaymentEventWorker(logger *slog.Logger, paymentService service.PaymentService, paymentToken string) *PaymentEventWorker {
	return &PaymentEventWorker{logger: logger, paymentService: paymentService, paymentToken: paymentToken}
}

func (w *PaymentEventWorker) Start(ctx context.Context, ch <-chan []byte, errCh <-chan error) {
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("payment event worker stopped")
			return
		case err, ok := <-errCh:
			if ok && err != nil {
				w.logger.Error("payment worker pubsub error", "error", err)
			}
		case msg, ok := <-ch:
			if !ok {
				return
			}
			var evt order.OrderEvent
			if err := json.Unmarshal(msg, &evt); err != nil {
				w.logger.Warn("invalid order event payload", "error", err)
				continue
			}
			if evt.EventType != order.EventOrderCreated {
				continue
			}
			if err := w.paymentService.ProcessOrderPayment(ctx, evt.OrderID, w.paymentToken); err != nil {
				w.logger.Error("process order payment failed", "order_id", evt.OrderID, "error", err)
			}
		}
	}
}
