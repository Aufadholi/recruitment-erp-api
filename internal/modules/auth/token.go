package auth

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type contextKey string

const claimsContextKey contextKey = "auth_claims"

var ErrInvalidToken = errors.New("invalid token")

type Claims struct {
	UserID      uuid.UUID `json:"uid"`
	RoleCode    string    `json:"role"`
	Permissions []string  `json:"perms"`
	jwt.RegisteredClaims
}

func (c *Claims) HasPermission(perms string) bool {
	if c.RoleCode == "SUPER_ADMIN" {
		return true
	}
	return slices.Contains(c.Permissions, perms)
}

type TokenManager struct {
	secret         []byte
	expireDuration time.Duration
}

func NewTokenManager(secret string, expireHours int) *TokenManager {
	if expireHours <= 0 {
		expireHours = 24
	}
	return &TokenManager{
		secret:         []byte(secret),
		expireDuration: time.Duration(expireHours) * time.Hour,
	}
}

func (tm *TokenManager) Generate(userID uuid.UUID, roleCode string, perms []string) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(tm.expireDuration)

	claims := Claims{
		UserID:      userID,
		RoleCode:    roleCode,
		Permissions: perms,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(tm.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to sign token: %w", err)
	}

	return signed, expiresAt, nil
}

func (tm *TokenManager) Parse(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(
		tokenStr,
		&Claims{},
		func(t *jwt.Token) (any, error) {
			return tm.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

func ClaimsFromContext(ctx context.Context) (*Claims, bool) {
	claims, ok := ctx.Value(claimsContextKey).(*Claims)
	return claims, ok
}
