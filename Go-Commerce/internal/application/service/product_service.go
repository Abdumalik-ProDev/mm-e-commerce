package service

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"go-commerce/internal/application/dto"
	"go-commerce/internal/application/ports"
	"go-commerce/internal/domain/common"
	"go-commerce/internal/domain/product"
)

type ProductService interface {
	Create(ctx context.Context, req dto.CreateProductRequest) (*dto.ProductResponse, error)
	Update(ctx context.Context, id string, req dto.UpdateProductRequest) (*dto.ProductResponse, error)
	Delete(ctx context.Context, id string) error
	GetByID(ctx context.Context, id string) (*dto.ProductResponse, error)
	List(ctx context.Context, query dto.ListProductsQuery) (*dto.ListProductsResponse, error)
}

type productService struct {
	repo      product.Repository
	cache     ports.Cache
	validator *validator.Validate
}

func NewProductService(repo product.Repository, cache ports.Cache) ProductService {
	return &productService{repo: repo, cache: cache, validator: validator.New()}
}

func (s *productService) Create(ctx context.Context, req dto.CreateProductRequest) (*dto.ProductResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, common.NewAppError(common.CodeValidation, "invalid payload", err)
	}
	actor, err := MustActor(ctx)
	if err != nil {
		return nil, err
	}
	if actor.Role != common.RoleSeller && actor.Role != common.RoleAdmin {
		return nil, common.NewAppError(common.CodeForbidden, "seller access required", nil)
	}
	now := time.Now().UTC()
	p := &product.Product{
		ID:          uuid.NewString(),
		SellerID:    actor.UserID,
		Name:        req.Name,
		Description: req.Description,
		Category:    strings.ToLower(req.Category),
		PriceCents:  req.PriceCents,
		Active:      req.Active,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, common.NewAppError(common.CodeInternal, "create product", err)
	}
	_, _ = s.cache.Incr(ctx, "products:list:version")
	return toProductResponse(p), nil
}

func (s *productService) Update(ctx context.Context, id string, req dto.UpdateProductRequest) (*dto.ProductResponse, error) {
	actor, err := MustActor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.validator.Struct(req); err != nil {
		return nil, common.NewAppError(common.CodeValidation, "invalid payload", err)
	}
	p, err := s.repo.GetByID(ctx, id)
	if err != nil || p == nil {
		return nil, common.NewAppError(common.CodeNotFound, "product not found", err)
	}
	if actor.Role == common.RoleSeller && p.SellerID != actor.UserID {
		return nil, common.NewAppError(common.CodeForbidden, "cannot modify another seller product", nil)
	}
	if actor.Role != common.RoleSeller && actor.Role != common.RoleAdmin {
		return nil, common.NewAppError(common.CodeForbidden, "insufficient permissions", nil)
	}
	if req.Name != "" {
		p.Name = req.Name
	}
	if req.Description != "" {
		p.Description = req.Description
	}
	if req.Category != "" {
		p.Category = strings.ToLower(req.Category)
	}
	if req.PriceCents != nil {
		p.PriceCents = *req.PriceCents
	}
	if req.Active != nil {
		p.Active = *req.Active
	}
	p.UpdatedAt = time.Now().UTC()
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, common.NewAppError(common.CodeInternal, "update product", err)
	}
	_, _ = s.cache.Incr(ctx, "products:list:version")
	return toProductResponse(p), nil
}

func (s *productService) Delete(ctx context.Context, id string) error {
	actor, err := MustActor(ctx)
	if err != nil {
		return err
	}
	p, err := s.repo.GetByID(ctx, id)
	if err != nil || p == nil {
		return common.NewAppError(common.CodeNotFound, "product not found", err)
	}
	if actor.Role == common.RoleSeller && p.SellerID != actor.UserID {
		return common.NewAppError(common.CodeForbidden, "cannot delete another seller product", nil)
	}
	if actor.Role != common.RoleSeller && actor.Role != common.RoleAdmin {
		return common.NewAppError(common.CodeForbidden, "insufficient permissions", nil)
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return common.NewAppError(common.CodeInternal, "delete product", err)
	}
	_, _ = s.cache.Incr(ctx, "products:list:version")
	return nil
}

func (s *productService) GetByID(ctx context.Context, id string) (*dto.ProductResponse, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil || p == nil {
		return nil, common.NewAppError(common.CodeNotFound, "product not found", err)
	}
	return toProductResponse(p), nil
}

func (s *productService) List(ctx context.Context, query dto.ListProductsQuery) (*dto.ListProductsResponse, error) {
	filters := product.ListFilters{
		Pagination: common.Pagination{Page: query.Page, Size: query.Size},
		Query:      query.Q,
		SortBy:     query.Sort,
		Order:      strings.ToLower(query.Order),
		Category:   strings.ToLower(query.Category),
		MinPrice:   query.MinPrice,
		MaxPrice:   query.MaxPrice,
		SellerID:   query.SellerID,
		ActiveOnly: true,
	}.Normalize()

	version, err := s.cache.Get(ctx, "products:list:version")
	if err != nil || version == "" {
		version = "0"
	}
	b, _ := json.Marshal(filters)
	h := sha1.Sum(b)
	key := fmt.Sprintf("products:list:v%s:%s", version, hex.EncodeToString(h[:]))
	if cached, err := s.cache.Get(ctx, key); err == nil && cached != "" {
		var res dto.ListProductsResponse
		if err := json.Unmarshal([]byte(cached), &res); err == nil {
			return &res, nil
		}
	}

	items, total, err := s.repo.List(ctx, filters)
	if err != nil {
		return nil, common.NewAppError(common.CodeInternal, "list products", err)
	}
	out := dto.ListProductsResponse{
		Items: make([]dto.ProductResponse, 0, len(items)),
		Meta:  common.PageMeta{Page: filters.Pagination.Page, Size: filters.Pagination.Size, Total: total},
	}
	for _, p := range items {
		out.Items = append(out.Items, *toProductResponse(&p))
	}
	if payload, err := json.Marshal(out); err == nil {
		_ = s.cache.Set(ctx, key, string(payload), 120*time.Second)
	}
	return &out, nil
}

func toProductResponse(p *product.Product) *dto.ProductResponse {
	return &dto.ProductResponse{
		ID:          p.ID,
		SellerID:    p.SellerID,
		Name:        p.Name,
		Description: p.Description,
		Category:    p.Category,
		PriceCents:  p.PriceCents,
		Active:      p.Active,
	}
}
