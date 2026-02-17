package service

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/uuid"

	"go-commerce/internal/application/dto"
	"go-commerce/internal/application/ports"
	"go-commerce/internal/domain/common"
	"go-commerce/internal/domain/inventory"
	"go-commerce/internal/domain/order"
	"go-commerce/internal/domain/payment"
)

type PaymentService interface {
	PayOrder(ctx context.Context, orderID, paymentToken string) (*dto.PaymentResponse, error)
	ProcessOrderPayment(ctx context.Context, orderID, paymentToken string) error
}

type paymentService struct {
	paymentRepo payment.Repository
	orderRepo   order.Repository
	invRepo     inventory.Repository
	outboxRepo  order.OutboxRepository
	tx          ports.TxManager
	clock       ports.Clock
}

func NewPaymentService(paymentRepo payment.Repository, orderRepo order.Repository, invRepo inventory.Repository, outboxRepo order.OutboxRepository, tx ports.TxManager, clock ports.Clock) PaymentService {
	return &paymentService{paymentRepo: paymentRepo, orderRepo: orderRepo, invRepo: invRepo, outboxRepo: outboxRepo, tx: tx, clock: clock}
}

func (s *paymentService) PayOrder(ctx context.Context, orderID, paymentToken string) (*dto.PaymentResponse, error) {
	actor, err := MustActor(ctx)
	if err != nil {
		return nil, err
	}
	if actor.Role == common.RoleCustomer {
		o, err := s.orderRepo.GetByID(ctx, orderID)
		if err != nil || o == nil || o.UserID != actor.UserID {
			return nil, common.NewAppError(common.CodeForbidden, "cannot pay this order", nil)
		}
	}
	status := payment.StatusSuccess
	failureReason := ""
	if strings.HasPrefix(paymentToken, "fail_") {
		status = payment.StatusFailed
		failureReason = "mock payment failed"
	}
	var result dto.PaymentResponse
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		o, err := s.orderRepo.GetByID(txCtx, orderID)
		if err != nil || o == nil {
			return common.NewAppError(common.CodeNotFound, "order not found", err)
		}
		if o.Status == order.StatusPaid {
			result = dto.PaymentResponse{OrderID: orderID, Status: string(payment.StatusSuccess), ProviderRef: "already_paid"}
			return nil
		}
		now := s.clock.Now()
		pay := &payment.Payment{
			ID:            uuid.NewString(),
			OrderID:       orderID,
			AmountCents:   o.TotalCents,
			Status:        status,
			ProviderRef:   "mock_" + uuid.NewString(),
			FailureReason: failureReason,
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		if err := s.paymentRepo.Upsert(txCtx, pay); err != nil {
			return common.NewAppError(common.CodeInternal, "upsert payment", err)
		}
		eventType := order.EventOrderPaid
		orderStatus := order.StatusPaid
		if status == payment.StatusFailed {
			eventType = order.EventOrderPaymentFailed
			orderStatus = order.StatusPaymentFailed
		}
		if err := s.orderRepo.UpdateStatus(txCtx, orderID, orderStatus); err != nil {
			return common.NewAppError(common.CodeInternal, "update order status", err)
		}
		if status == payment.StatusSuccess {
			if err := s.invRepo.ConfirmByOrderID(txCtx, orderID); err != nil {
				return common.NewAppError(common.CodeInternal, "confirm reservation", err)
			}
			if err := s.invRepo.ApplyConfirmedDeductions(txCtx, orderID); err != nil {
				return common.NewAppError(common.CodeInternal, "apply deduction", err)
			}
		} else {
			if err := s.invRepo.ReleaseByOrderID(txCtx, orderID); err != nil {
				return common.NewAppError(common.CodeInternal, "release reservations", err)
			}
		}
		evt := order.OrderEvent{
			EventID:    uuid.NewString(),
			EventType:  eventType,
			OrderID:    orderID,
			UserID:     o.UserID,
			Status:     orderStatus,
			OccurredAt: now,
			Payload: map[string]interface{}{
				"provider_ref":   pay.ProviderRef,
				"failure_reason": pay.FailureReason,
			},
		}
		payload, _ := json.Marshal(evt)
		if err := s.outboxRepo.Insert(txCtx, order.OutboxEvent{
			ID:          evt.EventID,
			AggregateID: orderID,
			Type:        string(evt.EventType),
			Payload:     payload,
			OccurredAt:  now.Unix(),
		}); err != nil {
			return common.NewAppError(common.CodeInternal, "insert outbox event", err)
		}
		result = dto.PaymentResponse{OrderID: orderID, Status: string(status), ProviderRef: pay.ProviderRef, FailureReason: pay.FailureReason}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *paymentService) ProcessOrderPayment(ctx context.Context, orderID, paymentToken string) error {
	_, err := s.PayOrder(WithActor(ctx, Actor{Role: common.RoleAdmin, UserID: "system"}), orderID, paymentToken)
	return err
}
