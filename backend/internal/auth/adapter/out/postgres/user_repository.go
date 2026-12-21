// Package postgres implements repositories on PostgreSQL via sqlc + pgx.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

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
		Email:           user.NormalizeEmail(u.Email),
		PasswordHash:    u.PasswordHash,
		FullName:        u.FullName,
		Role:            string(u.Role),
		EmailVerifiedAt: optTime(u.EmailVerifiedAt),
		GoogleSub:       optString(u.GoogleSub),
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

// UpdatePassword stores the hash and the moment it changed (microseconds, as Postgres keeps them).
func (r *UserRepository) UpdatePassword(ctx context.Context, id, hash string, changedAt time.Time) error {
	n, err := r.q.UpdatePassword(ctx, sqlc.UpdatePasswordParams{ID: id, PasswordHash: hash, PasswordChangedAt: &changedAt})
	if err != nil {
		return mapNotFound(err)
	}
	if n == 0 {
		return user.ErrNotFound
	}
	return nil
}

// UpdateFullName changes the display name and returns the user.
func (r *UserRepository) UpdateFullName(ctx context.Context, id, fullName string) (user.User, error) {
	row, err := r.q.UpdateFullName(ctx, sqlc.UpdateFullNameParams{ID: id, FullName: fullName})
	if err != nil {
		return user.User{}, mapNotFound(err)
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
	var changed time.Time
	if r.PasswordChangedAt != nil {
		changed = *r.PasswordChangedAt
	}
	var verified time.Time
	if r.EmailVerifiedAt != nil {
		verified = *r.EmailVerifiedAt
	}
	var sub string
	if r.GoogleSub != nil {
		sub = *r.GoogleSub
	}
	return user.User{
		PasswordChangedAt: changed,
		GoogleSub:         sub,
		EmailVerifiedAt:   verified,
		ID:                r.ID,
		Email:             r.Email,
		PasswordHash:      r.PasswordHash,
		FullName:          r.FullName,
		Role:              user.Role(r.Role),
		CreatedAt:         r.CreatedAt,
		UpdatedAt:         r.UpdatedAt,
	}
}

// FindByGoogleSub looks a user up by the linked Google account id.
func (r *UserRepository) FindByGoogleSub(ctx context.Context, sub string) (user.User, error) {
	row, err := r.q.GetUserByGoogleSub(ctx, &sub)
	if err != nil {
		return user.User{}, mapNotFound(err)
	}
	return toDomain(row), nil
}

// LinkGoogle runs one guarded UPDATE (see db/queries/users.sql).
func (r *UserRepository) LinkGoogle(ctx context.Context, id, sub string, at time.Time) (user.User, error) {
	row, err := r.q.LinkGoogle(ctx, sqlc.LinkGoogleParams{ID: id, GoogleSub: &sub, PasswordChangedAt: &at})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // this Google account is on another user
			return user.User{}, user.ErrEmailTaken
		}
		return user.User{}, mapNotFound(err)
	}
	return toDomain(row), nil
}

// MarkEmailVerified sets email_verified_at unless it is already set.
func (r *UserRepository) MarkEmailVerified(ctx context.Context, id string, at time.Time) error {
	n, err := r.q.MarkEmailVerified(ctx, sqlc.MarkEmailVerifiedParams{ID: id, EmailVerifiedAt: &at})
	if err != nil {
		return mapNotFound(err)
	}
	if n == 0 {
		return user.ErrNotFound
	}
	return nil
}

func optTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func optString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
