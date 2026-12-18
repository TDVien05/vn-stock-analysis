// Package postgres implements repositories on PostgreSQL via sqlc + pgx.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"stock-analysis/backend/internal/auth/adapter/out/postgres/sqlc"
	user "stock-analysis/backend/internal/auth/domain"
	"stock-analysis/backend/internal/auth/port/out"
)

// UserRepository implements out.UserRepository.
type UserRepository struct{ q *sqlc.Queries }

var _ out.UserRepository = (*UserRepository)(nil)

// NewUserRepository returns a repository backed by the pool.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{q: sqlc.New(pool)}
}

// FindByEmail looks a user up by email (case-insensitive).
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (user.User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		return user.User{}, mapNotFound(err)
	}
	return toDomain(row), nil
}

// FindByID looks a user up by id. A malformed id is treated as not found.
func (r *UserRepository) FindByID(ctx context.Context, id string) (user.User, error) {
	row, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" { // invalid_text_representation
			return user.User{}, user.ErrNotFound
		}
		return user.User{}, mapNotFound(err)
	}
	return toDomain(row), nil
}

// Create inserts a new user.
func (r *UserRepository) Create(ctx context.Context, u user.User) (user.User, error) {
	row, err := r.q.CreateUser(ctx, sqlc.CreateUserParams{
		Email:        user.NormalizeEmail(u.Email),
		PasswordHash: u.PasswordHash,
		FullName:     u.FullName,
		Role:         string(u.Role),
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
			return user.User{}, user.ErrEmailTaken
		}
		return user.User{}, fmt.Errorf("insert user: %w", err)
	}
	return toDomain(row), nil
}

func mapNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return user.ErrNotFound
	}
	return fmt.Errorf("query user: %w", err)
}

func toDomain(r sqlc.User) user.User {
	return user.User{
		ID:           r.ID,
		Email:        r.Email,
		PasswordHash: r.PasswordHash,
		FullName:     r.FullName,
		Role:         user.Role(r.Role),
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}
}
