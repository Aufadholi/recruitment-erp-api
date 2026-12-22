package auth

import (
	"net/http"
	"testing"
	"time"
)

func TestGenerateOpaqueTokenAndHash(t *testing.T) {
	t1, err := GenerateOpaqueToken()
	if err != nil {
		t.Fatalf("GenerateOpaqueToken t1: %v", err)
	}
	t2, err := GenerateOpaqueToken()
	if err != nil {
		t.Fatalf("GenerateOpaqueToken t2: %v", err)
	}
	if t1 == "" || t2 == "" {
		t.Fatal("expected non-empty opaque tokens")
	}
	if t1 == t2 {
		t.Fatal("expected distinct random opaque tokens")
	}

	h1 := HashRefreshToken(t1)
	h2 := HashRefreshToken(t1)
	if len(h1) != 64 {
		t.Fatalf("got hash length %d, want 64 (SHA-256 hex)", len(h1))
	}
	if h1 != h2 {
		t.Fatal("expected deterministic hash for identical input")
	}
	if h1 == HashRefreshToken(t2) {
		t.Fatal("expected distinct hashes for distinct inputs")
	}
}

func TestCookieConfig_BuildAndClear(t *testing.T) {
	cfg := NewCookieConfig(true, http.SameSiteLaxMode)
	ttl := 24 * time.Hour

	c := cfg.BuildRefreshCookie(AdminRefreshCookieName, AdminRefreshCookiePath, "sample-token", ttl)
	if c.Name != AdminRefreshCookieName {
		t.Errorf("got Name %q, want %q", c.Name, AdminRefreshCookieName)
	}
	if c.Path != AdminRefreshCookiePath {
		t.Errorf("got Path %q, want %q", c.Path, AdminRefreshCookiePath)
	}
	if !c.HttpOnly {
		t.Error("expected HttpOnly=true")
	}
	if !c.Secure {
		t.Error("expected Secure=true")
	}
	if c.SameSite != http.SameSiteLaxMode {
		t.Errorf("got SameSite %v, want Lax", c.SameSite)
	}
	if c.MaxAge != int(ttl.Seconds()) {
		t.Errorf("got MaxAge %d, want %d", c.MaxAge, int(ttl.Seconds()))
	}

	cleared := cfg.ClearRefreshCookie(PortalRefreshCookieName, PortalRefreshCookiePath)
	if cleared.Name != PortalRefreshCookieName || cleared.Path != PortalRefreshCookiePath {
		t.Errorf("unexpected cleared cookie identity: %+v", cleared)
	}
	if cleared.Value != "" || cleared.MaxAge != -1 || !cleared.HttpOnly {
		t.Errorf("unexpected cleared cookie attributes: %+v", cleared)
	}
}
