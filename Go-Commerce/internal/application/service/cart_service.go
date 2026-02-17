package service

import (
	"context"

	"go-commerce/internal/application/dto"
	"go-commerce/internal/domain/cart"
	"go-commerce/internal/domain/common"
	"go-commerce/internal/domain/product"
)

type CartService interface {
	Get(ctx context.Context) (*dto.CartResponse, error)
	AddItem(ctx context.Context, req dto.AddCartItemRequest) error
	UpdateItem(ctx context.Context, itemID string, req dto.UpdateCartItemRequest) error
	DeleteItem(ctx context.Context, itemID string) error
	Clear(ctx context.Context) error
}

type cartService struct {
	repo        cart.Repository
	productRepo product.Repository
}

func NewCartService(repo cart.Repository, productRepo product.Repository) CartService {
	return &cartService{repo: repo, productRepo: productRepo}
}

func (s *cartService) Get(ctx context.Context) (*dto.CartResponse, error) {
	actor, err := MustActor(ctx)
	if err != nil {
		return nil, err
	}
	c, err := s.repo.GetOrCreateByUserID(ctx, actor.UserID)
	if err != nil {
		return nil, common.NewAppError(common.CodeInternal, "get cart", err)
	}
	return toCartResponse(c), nil
}

func (s *cartService) AddItem(ctx context.Context, req dto.AddCartItemRequest) error {
	actor, err := MustActor(ctx)
	if err != nil {
		return err
	}
	if req.Quantity <= 0 {
		return common.NewAppError(common.CodeValidation, "quantity must be greater than 0", nil)
	}
	p, err := s.productRepo.GetByID(ctx, req.ProductID)
	if err != nil || p == nil || !p.Active {
		return common.NewAppError(common.CodeNotFound, "active product not found", err)
	}
	c, err := s.repo.GetOrCreateByUserID(ctx, actor.UserID)
	if err != nil {
		return common.NewAppError(common.CodeInternal, "get cart", err)
	}
	if err := s.repo.UpsertItem(ctx, c.ID, req.ProductID, req.Quantity, p.PriceCents, p.Name); err != nil {
		return common.NewAppError(common.CodeInternal, "add cart item", err)
	}
	return nil
}

func (s *cartService) UpdateItem(ctx context.Context, itemID string, req dto.UpdateCartItemRequest) error {
	if req.Quantity <= 0 {
		return common.NewAppError(common.CodeValidation, "quantity must be greater than 0", nil)
	}
	if err := s.repo.UpdateItemQuantity(ctx, itemID, req.Quantity); err != nil {
		return common.NewAppError(common.CodeInternal, "update cart item", err)
	}
	return nil
}

func (s *cartService) DeleteItem(ctx context.Context, itemID string) error {
	if err := s.repo.DeleteItem(ctx, itemID); err != nil {
		return common.NewAppError(common.CodeInternal, "delete cart item", err)
	}
	return nil
}

func (s *cartService) Clear(ctx context.Context) error {
	actor, err := MustActor(ctx)
	if err != nil {
		return err
	}
	c, err := s.repo.GetOrCreateByUserID(ctx, actor.UserID)
	if err != nil {
		return common.NewAppError(common.CodeInternal, "get cart", err)
	}
	if err := s.repo.Clear(ctx, c.ID); err != nil {
		return common.NewAppError(common.CodeInternal, "clear cart", err)
	}
	return nil
}

func toCartResponse(c *cart.Cart) *dto.CartResponse {
	out := &dto.CartResponse{
		ID:     c.ID,
		UserID: c.UserID,
		Items:  make([]dto.CartItemResponse, 0, len(c.Items)),
	}
	for _, it := range c.Items {
		subtotal := it.Quantity * it.UnitPrice
		out.TotalCents += subtotal
		out.Items = append(out.Items, dto.CartItemResponse{
			ID:          it.ID,
			ProductID:   it.ProductID,
			ProductName: it.ProductName,
			Quantity:    it.Quantity,
			UnitPrice:   it.UnitPrice,
			Subtotal:    subtotal,
		})
	}
	return out
}
