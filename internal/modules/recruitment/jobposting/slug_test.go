package jobposting

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestBuildPostingSlug(t *testing.T) {
	id := uuid.MustParse("01950000-1111-7000-8000-000000000001")

	got := buildPostingSlug("Senior Backend Engineer (Go / PostgreSQL)", id)
	want := "senior-backend-engineer-go-postgresql-01950000"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	longTitle := strings.Repeat("a", 200)
	longSlug := buildPostingSlug(longTitle, id)
	if len(longSlug) > 160 {
		t.Errorf("expected slug length <= 160, got %d", len(longSlug))
	}
}
