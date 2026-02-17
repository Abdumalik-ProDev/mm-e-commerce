package service

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"go-commerce/internal/application/dto"
	"go-commerce/internal/application/ports"
	"go-commerce/internal/domain/cart"
	"go-commerce/internal/domain/common"
	"go-commerce/internal/domain/inventory"
	"go-commerce/internal/domain/order"
)

type PaymentProcessor interface {
	ProcessOrderPayment(ctx context.Context, orderID, paymentToken string) error
}

type OrderService interface {
	Checkout(ctx context.Context, req dto.CheckoutRequest, paymentMode string, paymentProcessor PaymentProcessor) (*dto.OrderResponse, error)
	List(ctx context.Context, query dto.ListOrdersQuery) (*dto.ListOrdersResponse, error)
	GetByID(ctx context.Context, orderID string) (*dto.OrderResponse, error)
}

type orderService struct {
	orderRepo  order.Repository
	cartRepo   cart.Repository
	invRepo    inventory.Repository
	outboxRepo order.OutboxRepository
	tx         ports.TxManager
	clock      ports.Clock
}

func NewOrderService(orderRepo order.Repository, cartRepo cart.Repository, invRepo inventory.Repository, outboxRepo order.OutboxRepository, tx ports.TxManager, clock ports.Clock) OrderService {
	return &orderService{orderRepo: orderRepo, cartRepo: cartRepo, invRepo: invRepo, outboxRepo: outboxRepo, tx: tx, clock: clock}
}

func (s *orderService) Checkout(ctx context.Context, req dto.CheckoutRequest, paymentMode string, paymentProcessor PaymentProcessor) (*dto.OrderResponse, error) {
	actor, err := MustActor(ctx)
	if err != nil {
		return nil, err
	}
	if actor.Role != common.RoleCustomer {
		return nil, common.NewAppError(common.CodeForbidden, "only customer can checkout", nil)
	}
	var created *order.Order
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		c, err := s.cartRepo.GetOrCreateByUserID(txCtx, actor.UserID)
		if err != nil {
			return common.NewAppError(common.CodeInternal, "load cart", err)
		}
		if len(c.Items) == 0 {
			return common.NewAppError(common.CodeValidation, "cart is empty", nil)
		}
		for _, it := range c.Items {
			inv, err := s.invRepo.GetByProductID(txCtx, it.ProductID, true)
			if err != nil || inv == nil {
				return common.NewAppError(common.CodeNotFound, "inventory not found", err)
			}
			available := inv.Stock - inv.Reserved
			if available < it.Quantity {
				return common.NewAppError(common.CodeConflict, "insufficient stock", nil)
			}
		}
		now := s.clock.Now()
		created = &order.Order{
			ID:        uuid.NewString(),
			UserID:    actor.UserID,
			Status:    order.StatusPendingPayment,
			CreatedAt: now,
			UpdatedAt: now,
			Items:     make([]order.OrderItem, 0, len(c.Items)),
		}
		for _, it := range c.Items {
			subtotal := it.Quantity * it.UnitPrice
			created.TotalCents += subtotal
			created.Items = append(created.Items, order.OrderItem{
				ID:          uuid.NewString(),
				OrderID:     created.ID,
				ProductID:   it.ProductID,
				ProductName: it.ProductName,
				Quantity:    it.Quantity,
				UnitPrice:   it.UnitPrice,
				Subtotal:    subtotal,
			})
			if err := s.invRepo.Reserve(txCtx, &inventory.Reservation{
				ID:        uuid.NewString(),
				OrderID:   created.ID,
				ProductID: it.ProductID,
				Quantity:  it.Quantity,
				Status:    inventory.ReservationPending,
				CreatedAt: now,
				UpdatedAt: now,
			}); err != nil {
				return common.NewAppError(common.CodeInternal, "reserve stock", err)
			}
		}
		if err := s.orderRepo.Create(txCtx, created); err != nil {
			return common.NewAppError(common.CodeInternal, "create order", err)
		}
		if err := s.cartRepo.Clear(txCtx, c.ID); err != nil {
			return common.NewAppError(common.CodeInternal, "clear cart", err)
		}
		evt := order.OrderEvent{
			EventID:    uuid.NewString(),
			EventType:  order.EventOrderCreated,
			OrderID:    created.ID,
			UserID:     actor.UserID,
			Status:     order.StatusPendingPayment,
			OccurredAt: now,
			Payload: map[string]interface{}{
				"total_cents": created.TotalCents,
			},
		}
		payload, _ := json.Marshal(evt)
		return s.outboxRepo.Insert(txCtx, order.OutboxEvent{
			ID:          evt.EventID,
			AggregateID: created.ID,
			Type:        string(evt.EventType),
			Payload:     payload,
			OccurredAt:  now.Unix(),
		})
	})
	if err != nil {
		return nil, err
	}
	if paymentMode == "sync" && req.PaymentToken != "" && paymentProcessor != nil {
		_ = paymentProcessor.ProcessOrderPayment(ctx, created.ID, req.PaymentToken)
		fresh, freshErr := s.orderRepo.GetByID(ctx, created.ID)
		if freshErr == nil && fresh != nil {
			created = fresh
		}
	}
	return toOrderResponse(created), nil
}

func (s *orderService) List(ctx context.Context, query dto.ListOrdersQuery) (*dto.ListOrdersResponse, error) {
	actor, err := MustActor(ctx)
	if err != nil {
		return nil, err
	}
	pagination := common.Pagination{Page: query.Page, Size: query.Size}.Normalize()
	filters := order.ListFilters{Pagination: pagination}
	if query.Status != "" {
		st := order.Status(query.Status)
		filters.Status = &st
	}
	var items []order.Order
	var total int
	if actor.Role == common.RoleSeller {
		items, total, err = s.orderRepo.ListBySellerID(ctx, actor.UserID, filters)
	} else {
		items, total, err = s.orderRepo.ListByUserID(ctx, actor.UserID, filters)
	}
	if err != nil {
		return nil, common.NewAppError(common.CodeInternal, "list orders", err)
	}
	out := &dto.ListOrdersResponse{
		Items: make([]dto.OrderResponse, 0, len(items)),
		Meta:  common.PageMeta{Page: pagination.Page, Size: pagination.Size, Total: total},
	}
	for _, o := range items {
		out.Items = append(out.Items, *toOrderResponse(&o))
	}
	return out, nil
}

func (s *orderService) GetByID(ctx context.Context, orderID string) (*dto.OrderResponse, error) {
	actor, err := MustActor(ctx)
	if err != nil {
		return nil, err
	}
	o, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil || o == nil {
		return nil, common.NewAppError(common.CodeNotFound, "order not found", err)
	}
	if actor.Role == common.RoleCustomer && o.UserID != actor.UserID {
		return nil, common.NewAppError(common.CodeForbidden, "cannot access this order", nil)
	}
	if actor.Role == common.RoleSeller && o.SellerID != actor.UserID {
		return nil, common.NewAppError(common.CodeForbidden, "cannot access this order", nil)
	}
	return toOrderResponse(o), nil
}

func toOrderResponse(o *order.Order) *dto.OrderResponse {
	res := &dto.OrderResponse{
		ID:         o.ID,
		UserID:     o.UserID,
		SellerID:   o.SellerID,
		Status:     string(o.Status),
		TotalCents: o.TotalCents,
		Items:      make([]dto.OrderItemResponse, 0, len(o.Items)),
	}
	for _, it := range o.Items {
		res.Items = append(res.Items, dto.OrderItemResponse{
			ID:          it.ID,
			ProductID:   it.ProductID,
			ProductName: it.ProductName,
			Quantity:    it.Quantity,
			UnitPrice:   it.UnitPrice,
			Subtotal:    it.Subtotal,
		})
	}
	return res
}
