package service

import (
	"context"

	"go-commerce/internal/domain/common"
	"go-commerce/internal/domain/inventory"
	"go-commerce/internal/domain/product"
)

type InventoryService interface {
	Get(ctx context.Context, productID string) (*inventory.Inventory, error)
	UpdateStock(ctx context.Context, productID string, stock int64) error
}

type inventoryService struct {
	invRepo     inventory.Repository
	productRepo product.Repository
}

func NewInventoryService(invRepo inventory.Repository, productRepo product.Repository) InventoryService {
	return &inventoryService{invRepo: invRepo, productRepo: productRepo}
}

func (s *inventoryService) Get(ctx context.Context, productID string) (*inventory.Inventory, error) {
	inv, err := s.invRepo.GetByProductID(ctx, productID, false)
	if err != nil || inv == nil {
		return nil, common.NewAppError(common.CodeNotFound, "inventory not found", err)
	}
	return inv, nil
}

func (s *inventoryService) UpdateStock(ctx context.Context, productID string, stock int64) error {
	actor, err := MustActor(ctx)
	if err != nil {
		return err
	}
	if actor.Role != common.RoleAdmin && actor.Role != common.RoleSeller {
		return common.NewAppError(common.CodeForbidden, "insufficient permissions", nil)
	}
	p, err := s.productRepo.GetByID(ctx, productID)
	if err != nil || p == nil {
		return common.NewAppError(common.CodeNotFound, "product not found", err)
	}
	if actor.Role == common.RoleSeller && p.SellerID != actor.UserID {
		return common.NewAppError(common.CodeForbidden, "cannot modify another seller inventory", nil)
	}
	if stock < 0 {
		return common.NewAppError(common.CodeValidation, "stock cannot be negative", nil)
	}
	if err := s.invRepo.UpsertStock(ctx, productID, stock); err != nil {
		return common.NewAppError(common.CodeInternal, "update stock", err)
	}
	return nil
}
