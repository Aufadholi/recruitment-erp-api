package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"recruitment-erp-api/internal/gen/model"
	"recruitment-erp-api/internal/gen/query"
)

const (
	AdminRefreshCookieName  = "erp_refresh_token"
	AdminRefreshCookiePath  = "/api/v1/auth"
	PortalRefreshCookieName = "portal_refresh_token"
	PortalRefreshCookiePath = "/api/v1/portal/auth"
)

var (
	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
	ErrRefreshTokenReused  = errors.New("refresh token reuse detected")
)

type CookieConfig struct {
	Secure   bool
	SameSite http.SameSite
}

func NewCookieConfig(secure bool, sameSite http.SameSite) CookieConfig {
	if sameSite == 0 {
		sameSite = http.SameSiteLaxMode
	}
	return CookieConfig{
		Secure:   secure,
		SameSite: sameSite,
	}
}

func (c CookieConfig) BuildRefreshCookie(name, path, value string, ttl time.Duration) http.Cookie {
	sameSite := c.SameSite
	if sameSite == 0 {
		sameSite = http.SameSiteLaxMode
	}
	maxAge := int(ttl.Seconds())
	//nolint:gosec // G124: Secure & SameSite are configurable via env (Secure defaults to true in production).
	return http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		MaxAge:   maxAge,
		Expires:  time.Now().Add(ttl),
		HttpOnly: true,
		Secure:   c.Secure,
		SameSite: sameSite,
	}
}

func (c CookieConfig) ClearRefreshCookie(name, path string) http.Cookie {
	sameSite := c.SameSite
	if sameSite == 0 {
		sameSite = http.SameSiteLaxMode
	}
	//nolint:gosec // G124: Secure & SameSite are configurable via env (Secure defaults to true in production).
	return http.Cookie{
		Name:     name,
		Value:    "",
		Path:     path,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   c.Secure,
		SameSite: sameSite,
	}
}

func GenerateOpaqueToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate random token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

type RefreshStore struct {
	q   *query.Query
	ttl time.Duration
}

func NewRefreshStore(q *query.Query, ttl time.Duration) *RefreshStore {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return &RefreshStore{
		q:   q,
		ttl: ttl,
	}
}

func (rs *RefreshStore) TTL() time.Duration {
	return rs.ttl
}

func (rs *RefreshStore) Issue(ctx context.Context, actor ActorType, subjectID uuid.UUID) (string, time.Time, error) {
	rawToken, err := GenerateOpaqueToken()
	if err != nil {
		return "", time.Time{}, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return "", time.Time{}, fmt.Errorf("generate refresh token uuid: %w", err)
	}
	familyID, err := uuid.NewV7()
	if err != nil {
		return "", time.Time{}, fmt.Errorf("generate refresh family uuid: %w", err)
	}

	expiresAt := time.Now().Add(rs.ttl)
	entity := &model.RefreshToken{
		ID:        id,
		ActorType: string(actor),
		SubjectID: subjectID,
		FamilyID:  familyID,
		TokenHash: HashRefreshToken(rawToken),
		ExpiresAt: expiresAt,
	}

	if err := rs.q.RefreshToken.WithContext(ctx).Create(entity); err != nil {
		return "", time.Time{}, fmt.Errorf("store refresh token: %w", err)
	}

	return rawToken, expiresAt, nil
}

func (rs *RefreshStore) Rotate(ctx context.Context, actor ActorType, rawToken string) (uuid.UUID, string, time.Time, error) {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return uuid.Nil, "", time.Time{}, ErrInvalidRefreshToken
	}

	tokenHash := HashRefreshToken(rawToken)
	var (
		subjectID    uuid.UUID
		newRawToken  string
		newExpiresAt time.Time
		reused       bool
	)

	err := rs.q.Transaction(func(tx *query.Query) error {
		rt := tx.RefreshToken
		row, err := rt.WithContext(ctx).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(rt.TokenHash.Eq(tokenHash)).
			First()
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvalidRefreshToken
			}
			return fmt.Errorf("find refresh token: %w", err)
		}

		if row.ActorType != string(actor) {
			return ErrInvalidRefreshToken
		}

		now := time.Now()
		if row.RevokedAt != nil {
			// Deteksi reuse: token lama dipakai ulang setelah rotasi -> cabut seluruh family sesi.
			if _, err := rt.WithContext(ctx).
				Where(rt.FamilyID.Eq(row.FamilyID), rt.RevokedAt.IsNull()).
				UpdateSimple(rt.RevokedAt.Value(now)); err != nil {
				return fmt.Errorf("revoke compromised token family: %w", err)
			}
			reused = true
			return nil
		}

		if now.After(row.ExpiresAt) {
			return ErrInvalidRefreshToken
		}

		generated, err := GenerateOpaqueToken()
		if err != nil {
			return err
		}
		newID, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("generate rotated refresh token uuid: %w", err)
		}
		expiresAt := now.Add(rs.ttl)

		if _, err := rt.WithContext(ctx).
			Where(rt.ID.Eq(row.ID)).
			UpdateSimple(
				rt.RevokedAt.Value(now),
				rt.ReplacedBy.Value(newID),
			); err != nil {
			return fmt.Errorf("mark old refresh token revoked: %w", err)
		}

		if err := rt.WithContext(ctx).Create(&model.RefreshToken{
			ID:        newID,
			ActorType: row.ActorType,
			SubjectID: row.SubjectID,
			FamilyID:  row.FamilyID,
			TokenHash: HashRefreshToken(generated),
			ExpiresAt: expiresAt,
		}); err != nil {
			return fmt.Errorf("create rotated refresh token: %w", err)
		}

		subjectID = row.SubjectID
		newRawToken = generated
		newExpiresAt = expiresAt
		return nil
	})
	if err != nil {
		return uuid.Nil, "", time.Time{}, err
	}
	if reused {
		return uuid.Nil, "", time.Time{}, ErrRefreshTokenReused
	}

	return subjectID, newRawToken, newExpiresAt, nil
}

func (rs *RefreshStore) Revoke(ctx context.Context, actor ActorType, rawToken string) error {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return nil
	}

	rt := rs.q.RefreshToken
	_, err := rt.WithContext(ctx).
		Where(
			rt.TokenHash.Eq(HashRefreshToken(rawToken)),
			rt.ActorType.Eq(string(actor)),
			rt.RevokedAt.IsNull(),
		).
		UpdateSimple(rt.RevokedAt.Value(time.Now()))
	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

func (rs *RefreshStore) RevokeAllForSubject(ctx context.Context, actor ActorType, subjectID uuid.UUID) error {
	rt := rs.q.RefreshToken
	_, err := rt.WithContext(ctx).
		Where(
			rt.ActorType.Eq(string(actor)),
			rt.SubjectID.Eq(subjectID),
			rt.RevokedAt.IsNull(),
		).
		UpdateSimple(rt.RevokedAt.Value(time.Now()))
	if err != nil {
		return fmt.Errorf("revoke subject refresh tokens: %w", err)
	}
	return nil
}
