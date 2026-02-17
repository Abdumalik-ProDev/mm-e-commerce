package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"go-commerce/internal/domain/product"
	"go-commerce/internal/infrastructure/db"
)

type ProductPostgres struct {
	pool *pgxpool.Pool
}

func NewProductPostgres(pool *pgxpool.Pool) *ProductPostgres {
	return &ProductPostgres{pool: pool}
}

func (r *ProductPostgres) q(ctx context.Context) queryable {
	if tx, ok := db.TxFromContext(ctx); ok {
		return tx
	}
	return r.pool
}

func (r *ProductPostgres) Create(ctx context.Context, p *product.Product) error {
	q := `INSERT INTO products (id,seller_id,name,description,category,price_cents,active,created_at,updated_at)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`
	_, err := r.q(ctx).Exec(ctx, q, p.ID, p.SellerID, p.Name, p.Description, p.Category, p.PriceCents, p.Active, p.CreatedAt, p.UpdatedAt)
	return err
}

func (r *ProductPostgres) GetByID(ctx context.Context, id string) (*product.Product, error) {
	q := `SELECT id,seller_id,name,description,category,price_cents,active,created_at,updated_at FROM products WHERE id=$1`
	var p product.Product
	err := r.q(ctx).QueryRow(ctx, q, id).Scan(&p.ID, &p.SellerID, &p.Name, &p.Description, &p.Category, &p.PriceCents, &p.Active, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProductPostgres) Update(ctx context.Context, p *product.Product) error {
	q := `UPDATE products SET name=$2,description=$3,category=$4,price_cents=$5,active=$6,updated_at=$7 WHERE id=$1`
	_, err := r.q(ctx).Exec(ctx, q, p.ID, p.Name, p.Description, p.Category, p.PriceCents, p.Active, p.UpdatedAt)
	return err
}

func (r *ProductPostgres) Delete(ctx context.Context, id string) error {
	_, err := r.q(ctx).Exec(ctx, `DELETE FROM products WHERE id=$1`, id)
	return err
}

func (r *ProductPostgres) List(ctx context.Context, filters product.ListFilters) ([]product.Product, int, error) {
	f := filters.Normalize()
	allowedSort := map[string]string{
		"created_at": "created_at",
		"price":      "price_cents",
		"name":       "name",
	}
	sortBy, ok := allowedSort[f.SortBy]
	if !ok {
		sortBy = "created_at"
	}
	order := "DESC"
	if strings.ToLower(f.Order) == "asc" {
		order = "ASC"
	}
	clauses := []string{"1=1"}
	args := make([]interface{}, 0)
	idx := 1
	if f.Query != "" {
		clauses = append(clauses, fmt.Sprintf("(name ILIKE $%d OR description ILIKE $%d)", idx, idx))
		args = append(args, "%"+f.Query+"%")
		idx++
	}
	if f.Category != "" {
		clauses = append(clauses, fmt.Sprintf("category = $%d", idx))
		args = append(args, f.Category)
		idx++
	}
	if f.MinPrice != nil {
		clauses = append(clauses, fmt.Sprintf("price_cents >= $%d", idx))
		args = append(args, *f.MinPrice)
		idx++
	}
	if f.MaxPrice != nil {
		clauses = append(clauses, fmt.Sprintf("price_cents <= $%d", idx))
		args = append(args, *f.MaxPrice)
		idx++
	}
	if f.SellerID != "" {
		clauses = append(clauses, fmt.Sprintf("seller_id = $%d", idx))
		args = append(args, f.SellerID)
		idx++
	}
	if f.ActiveOnly {
		clauses = append(clauses, "active = TRUE")
	}
	where := strings.Join(clauses, " AND ")
	countQ := "SELECT COUNT(1) FROM products WHERE " + where
	var total int
	if err := r.q(ctx).QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	listQ := fmt.Sprintf("SELECT id,seller_id,name,description,category,price_cents,active,created_at,updated_at FROM products WHERE %s ORDER BY %s %s LIMIT $%d OFFSET $%d", where, sortBy, order, idx, idx+1)
	args = append(args, f.Pagination.Size, f.Pagination.Offset())
	rows, err := r.q(ctx).Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	result := make([]product.Product, 0)
	for rows.Next() {
		var p product.Product
		if err := rows.Scan(&p.ID, &p.SellerID, &p.Name, &p.Description, &p.Category, &p.PriceCents, &p.Active, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, err
		}
		result = append(result, p)
	}
	return result, total, rows.Err()
}
