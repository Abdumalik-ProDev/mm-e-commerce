package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"go-commerce/internal/domain/common"
	"go-commerce/internal/domain/user"
	"go-commerce/internal/infrastructure/db"
)

type UserPostgres struct {
	pool *pgxpool.Pool
}

func NewUserPostgres(pool *pgxpool.Pool) *UserPostgres {
	return &UserPostgres{pool: pool}
}

func (r *UserPostgres) q(ctx context.Context) queryable {
	if tx, ok := db.TxFromContext(ctx); ok {
		return tx
	}
	return r.pool
}

func (r *UserPostgres) Create(ctx context.Context, u *user.User) error {
	q := `INSERT INTO users (id,email,password_hash,full_name,role,created_at,updated_at)
	VALUES ($1,$2,$3,$4,$5,$6,$7)`
	_, err := r.q(ctx).Exec(ctx, q, u.ID, u.Email, u.PasswordHash, u.FullName, string(u.Role), u.CreatedAt, u.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return common.NewAppError(common.CodeConflict, "email already exists", err)
		}
		return err
	}
	return nil
}

func (r *UserPostgres) GetByID(ctx context.Context, id string) (*user.User, error) {
	q := `SELECT id,email,password_hash,full_name,role,created_at,updated_at FROM users WHERE id=$1`
	var u user.User
	var role string
	err := r.q(ctx).QueryRow(ctx, q, id).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &role, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.Role = common.Role(role)
	return &u, nil
}

func (r *UserPostgres) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	q := `SELECT id,email,password_hash,full_name,role,created_at,updated_at FROM users WHERE email=$1`
	var u user.User
	var role string
	err := r.q(ctx).QueryRow(ctx, q, email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &role, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.Role = common.Role(role)
	return &u, nil
}

func (r *UserPostgres) UpdateProfile(ctx context.Context, id, fullName string) error {
	_, err := r.q(ctx).Exec(ctx, `UPDATE users SET full_name=$2, updated_at=NOW() WHERE id=$1`, id, fullName)
	return err
}

func (r *UserPostgres) List(ctx context.Context, pagination common.Pagination, role *common.Role) ([]user.User, int, error) {
	p := pagination.Normalize()
	where := ""
	args := []interface{}{}
	if role != nil {
		where = " WHERE role=$1"
		args = append(args, string(*role))
	}
	countQ := `SELECT COUNT(1) FROM users` + where
	var total int
	if err := r.q(ctx).QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}
	listQ := `SELECT id,email,password_hash,full_name,role,created_at,updated_at FROM users` + where + ` ORDER BY created_at DESC LIMIT $` + fmt.Sprint(len(args)+1) + ` OFFSET $` + fmt.Sprint(len(args)+2)
	args = append(args, p.Size, p.Offset())
	rows, err := r.q(ctx).Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	result := make([]user.User, 0)
	for rows.Next() {
		var u user.User
		var rStr string
		if err := rows.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &rStr, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, 0, err
		}
		u.Role = common.Role(rStr)
		result = append(result, u)
	}
	return result, total, rows.Err()
}
