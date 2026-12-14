package jobposting

import "testing"

func TestCanTransition(t *testing.T) {
	tests := []struct {
		name string
		from string
		to   string
		want bool
	}{
		{name: "draft ke published", from: StatusDraft, to: StatusPublished, want: true},
		{name: "draft ke archived", from: StatusDraft, to: StatusArchived, want: true},
		{name: "draft ke closed ditolak", from: StatusDraft, to: StatusClosed, want: false},
		{name: "published ke closed", from: StatusPublished, to: StatusClosed, want: true},
		{name: "published ke draft (unpublish)", from: StatusPublished, to: StatusDraft, want: true},
		{name: "closed ke published (reopen)", from: StatusClosed, to: StatusPublished, want: true},
		{name: "archived ke published langsung ditolak", from: StatusArchived, to: StatusPublished, want: false},
		{name: "archived ke draft (restore)", from: StatusArchived, to: StatusDraft, want: true},
		{name: "status sama ditolak", from: StatusPublished, to: StatusPublished, want: false},
		{name: "status tidak dikenal", from: "UNKNOWN", to: StatusDraft, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := CanTransition(tc.from, tc.to); got != tc.want {
				t.Errorf("CanTransition(%q, %q) = %v, want %v", tc.from, tc.to, got, tc.want)
			}
		})
	}
}
