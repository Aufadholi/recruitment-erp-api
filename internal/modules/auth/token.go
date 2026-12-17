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

type ActorType string

const (
	ActorAdmin     ActorType = "admin"
	ActorApplicant ActorType = "applicant"
)

var ErrInvalidToken = errors.New("invalid token")

type Claims struct {
	ActorType   ActorType `json:"actor"`
	UserID      uuid.UUID `json:"uid"`
	RoleCode    string    `json:"role"`
	Permissions []string  `json:"perms"`
	jwt.RegisteredClaims
}

func (c *Claims) HasPermission(perms string) bool {
	if c.ActorType != ActorAdmin {
		return false
	}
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
	return tm.generateWithActor(ActorAdmin, userID, roleCode, perms)
}

func (tm *TokenManager) GenerateApplicant(applicantID uuid.UUID) (string, time.Time, error) {
	return tm.generateWithActor(ActorApplicant, applicantID, "APPLICANT", nil)
}

func (tm *TokenManager) generateWithActor(actor ActorType, subjectID uuid.UUID, roleCode string, perms []string) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(tm.expireDuration)

	claims := Claims{
		ActorType:   actor,
		UserID:      subjectID,
		RoleCode:    roleCode,
		Permissions: perms,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subjectID.String(),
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

func ApplicantIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	claims, ok := ClaimsFromContext(ctx)
	if !ok || claims.ActorType != ActorApplicant || claims.UserID == uuid.Nil {
		return uuid.Nil, false
	}
	return claims.UserID, true
}
