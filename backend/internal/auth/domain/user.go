// Package domain holds the user entity and its rules. No external imports.
package domain

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Role decides what a user may access.
type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

// Valid reports whether r is a known role.
func (r Role) Valid() bool { return r == RoleUser || r == RoleAdmin }

// User is an account that can sign in.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	FullName     string
	Role         Role
	CreatedAt    time.Time
	UpdatedAt    time.Time
	// PasswordChangedAt is zero until the password changes; sessions issued before it are refused.
	PasswordChangedAt time.Time
	// GoogleSub is the Google account id; empty when the account is not linked to Google.
	GoogleSub string
	// EmailVerifiedAt is zero until the user proves the address (Google sign-in or a reset mail).
	EmailVerifiedAt time.Time
}

// HasPassword is false for accounts made through Google: PasswordHash is empty and no password matches.
func (u User) HasPassword() bool { return u.PasswordHash != "" }

var (
	ErrNotFound           = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailTaken         = errors.New("email already registered")
	// ErrValidation wraps every input rule below; its text says which rule and is safe to show.
	ErrValidation = errors.New("invalid input")
)

// Input limits. bcrypt reads only the first 72 bytes, so longer passwords are refused, not cut.
const (
	MinPasswordChars = 8
	MaxPasswordBytes = 72
	MaxEmailLen      = 254
	MaxNameChars     = 80
)

// NormalizeEmail trims and lower-cases an email so lookups are case-insensitive.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidateEmail checks an email already passed through NormalizeEmail: a bare address, no display name.
func ValidateEmail(email string) error {
	if len(email) > MaxEmailLen {
		return fmt.Errorf("%w: email too long", ErrValidation)
	}
	a, err := mail.ParseAddress(email)
	if err != nil || a.Name != "" || a.Address != email {
		return fmt.Errorf("%w: email is not valid", ErrValidation)
	}
	return nil
}

// ValidatePassword applies the password policy.
func ValidatePassword(p string) error {
	switch {
	case strings.TrimSpace(p) == "":
		return fmt.Errorf("%w: password is blank", ErrValidation)
	case utf8.RuneCountInString(p) < MinPasswordChars:
		return fmt.Errorf("%w: password needs at least %d characters", ErrValidation, MinPasswordChars)
	case len(p) > MaxPasswordBytes:
		return fmt.Errorf("%w: password is longer than %d bytes", ErrValidation, MaxPasswordBytes)
	}
	return nil
}

// NormalizeName trims a display name and checks it: 1 to 80 characters, no control characters.
func NormalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	n := utf8.RuneCountInString(name)
	if n < 1 || n > MaxNameChars || strings.IndexFunc(name, unicode.IsControl) >= 0 || !utf8.ValidString(name) {
		return "", fmt.Errorf("%w: name must be 1-%d characters without control characters", ErrValidation, MaxNameChars)
	}
	return name, nil
}
