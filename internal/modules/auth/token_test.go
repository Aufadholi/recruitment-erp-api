package auth

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestTokenManager_GenerateAndParse(t *testing.T) {
	tm := NewTokenManager("super-secret-test-key-32-chars!!", 15*time.Minute)
	userID, err := uuid.NewV7()
	if err != nil {
		t.Fatalf("failed to generate uuid: %v", err)
	}

	perms := []string{"departments:read", "departments:write"}
	tokenStr, expiresAt, err := tm.Generate(userID, "HR_ADMIN", perms)
	if err != nil {
		t.Fatalf("expected no error generating token, got: %v", err)
	}

	if tokenStr == "" {
		t.Fatal("expected non-empty token string")
	}
	if time.Until(expiresAt) <= 0 {
		t.Fatalf("expected future expiration time, got: %v", expiresAt)
	}

	claims, err := tm.Parse(tokenStr)
	if err != nil {
		t.Fatalf("expected valid token, got error: %v", err)
	}
	if claims.UserID != userID {
		t.Errorf("got userID %v, want %v", claims.UserID, userID)
	}
	if claims.RoleCode != "HR_ADMIN" {
		t.Errorf("got role %q, want %q", claims.RoleCode, "HR_ADMIN")
	}
	if !slices.Equal(claims.Permissions, perms) {
		t.Errorf("got perms %v, want %v", claims.Permissions, perms)
	}
}

func TestTokenManager_InvalidCases(t *testing.T) {
	tm := NewTokenManager("secret-a", time.Hour)
	otherTM := NewTokenManager("secret-b", time.Hour)
	expiredTM := &TokenManager{
		secret:         []byte("secret-a"),
		expireDuration: -1 * time.Minute,
	}

	userID, _ := uuid.NewV7()
	wrongSecretToken, _, _ := otherTM.Generate(userID, "USER", nil)
	expiredToken, _, _ := expiredTM.Generate(userID, "USER", nil)

	tests := []struct {
		name  string
		token string
	}{
		{name: "token kosong", token: ""},
		{name: "format rusak", token: "bukan.token.jwt"},
		{name: "beda secret key", token: wrongSecretToken},
		{name: "token sudah expired", token: expiredToken},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tm.Parse(tc.token)
			if !errors.Is(err, ErrInvalidToken) {
				t.Errorf("got err %v, want %v", err, ErrInvalidToken)
			}
		})
	}
}

func TestClaims_HasPermission(t *testing.T) {
	tests := []struct {
		name       string
		claims     Claims
		permission string
		want       bool
	}{
		{
			name:       "super admin selalu diizinkan",
			claims:     Claims{ActorType: ActorAdmin, RoleCode: "SUPER_ADMIN"},
			permission: "apapun:write",
			want:       true,
		},
		{
			name:       "role biasa punya izin yang sesuai",
			claims:     Claims{ActorType: ActorAdmin, RoleCode: "HR_STAFF", Permissions: []string{"departments:read"}},
			permission: "departments:read",
			want:       true,
		},
		{
			name:       "role biasa tidak punya izin",
			claims:     Claims{ActorType: ActorAdmin, RoleCode: "HR_STAFF", Permissions: []string{"departments:read"}},
			permission: "departments:write",
			want:       false,
		},
		{
			name:       "pelamar tidak punya permission admin",
			claims:     Claims{ActorType: ActorApplicant, RoleCode: "APPLICANT", Permissions: []string{"departments:read"}},
			permission: "departments:read",
			want:       false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.claims.HasPermission(tc.permission)
			if got != tc.want {
				t.Errorf("HasPermission(%q) = %v, want %v", tc.permission, got, tc.want)
			}
		})
	}
}
