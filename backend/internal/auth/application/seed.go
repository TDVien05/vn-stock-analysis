package application

import (
	"context"
	"errors"
	"fmt"

	user "stock-analysis/backend/internal/auth/domain"
)

// EnsureAdmin creates the first admin account when the email is not registered yet.
// It returns true when a new account was created.
func (s *Service) EnsureAdmin(ctx context.Context, email, password, fullName string) (bool, error) {
	email = user.NormalizeEmail(email)
	if email == "" || password == "" {
		return false, nil
	}
	_, err := s.users.FindByEmail(ctx, email)
	if err == nil {
		return false, nil
	}
	if !errors.Is(err, user.ErrNotFound) {
		return false, fmt.Errorf("find admin: %w", err)
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return false, fmt.Errorf("hash admin password: %w", err)
	}
	_, err = s.users.Create(ctx, user.User{Email: email, PasswordHash: hash, FullName: fullName, Role: user.RoleAdmin, EmailVerifiedAt: s.now().UTC()})
	if errors.Is(err, user.ErrEmailTaken) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("create admin: %w", err)
	}
	return true, nil
}
