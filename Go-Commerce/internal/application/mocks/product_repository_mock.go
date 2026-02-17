package mocks

import (
	"context"

	"go-commerce/internal/domain/product"
)

type ProductRepositoryMock struct {
	CreateFn  func(ctx context.Context, p *product.Product) error
	GetByIDFn func(ctx context.Context, id string) (*product.Product, error)
	UpdateFn  func(ctx context.Context, p *product.Product) error
	DeleteFn  func(ctx context.Context, id string) error
	ListFn    func(ctx context.Context, filters product.ListFilters) ([]product.Product, int, error)
}

func (m *ProductRepositoryMock) Create(ctx context.Context, p *product.Product) error {
	return m.CreateFn(ctx, p)
}

func (m *ProductRepositoryMock) GetByID(ctx context.Context, id string) (*product.Product, error) {
	return m.GetByIDFn(ctx, id)
}

func (m *ProductRepositoryMock) Update(ctx context.Context, p *product.Product) error {
	return m.UpdateFn(ctx, p)
}

func (m *ProductRepositoryMock) Delete(ctx context.Context, id string) error {
	return m.DeleteFn(ctx, id)
}

func (m *ProductRepositoryMock) List(ctx context.Context, filters product.ListFilters) ([]product.Product, int, error) {
	return m.ListFn(ctx, filters)
}
