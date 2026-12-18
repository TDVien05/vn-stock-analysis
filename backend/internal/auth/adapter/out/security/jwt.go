package security

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	user "stock-analysis/backend/internal/auth/domain"
	"stock-analysis/backend/internal/auth/port/out"
)

// JWTIssuer implements out.TokenIssuer with HS256.
type JWTIssuer struct {
	secret []byte
	issuer string
	ttl    time.Duration
	now    func() time.Time
}

// NewJWTIssuer builds an issuer. secret must come from env.
func NewJWTIssuer(secret, issuer string, ttl time.Duration) *JWTIssuer {
	return &JWTIssuer{secret: []byte(secret), issuer: issuer, ttl: ttl, now: time.Now}
}

type accessClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// Issue signs an access token for the given claims.
func (j *JWTIssuer) Issue(c out.AccessClaims) (string, time.Time, error) {
	now := j.now()
	exp := now.Add(j.ttl)
	claims := accessClaims{
		Role: string(c.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   c.UserID,
			Issuer:    j.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(j.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign token: %w", err)
	}
	return s, exp, nil
}

// Verify checks signature, issuer and expiry, then returns the claims.
func (j *JWTIssuer) Verify(token string) (out.AccessClaims, error) {
	var claims accessClaims
	_, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) { return j.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(j.issuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(j.now),
	)
	if err != nil {
		return out.AccessClaims{}, err
	}
	role := user.Role(claims.Role)
	if claims.Subject == "" || !role.Valid() {
		return out.AccessClaims{}, errors.New("token missing subject or role")
	}
	return out.AccessClaims{UserID: claims.Subject, Role: role}, nil
}
