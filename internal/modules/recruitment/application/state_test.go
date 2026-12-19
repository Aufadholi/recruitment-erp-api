package application

import (
	"errors"
	"testing"
)

func TestResolveAdminTransition(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		from           string
		to             string
		wantStatusLast string
		wantNilLast    bool
		wantErr        error
	}{
		{
			name:        "APPLIED ke PSIKOTEST status_last null",
			from:        StatusApplied,
			to:          StatusPsikotest,
			wantNilLast: true,
		},
		{
			name:        "PSIKOTEST ke DISC status_last null",
			from:        StatusPsikotest,
			to:          StatusDISC,
			wantNilLast: true,
		},
		{
			name:        "DISC ke KRAEPELIN status_last null",
			from:        StatusDISC,
			to:          StatusKraepelin,
			wantNilLast: true,
		},
		{
			name:        "KRAEPELIN ke ACCEPTED status_last null",
			from:        StatusKraepelin,
			to:          StatusAccepted,
			wantNilLast: true,
		},
		{
			name:           "DISC ke REJECTED mengisi status_last DISC",
			from:           StatusDISC,
			to:             StatusRejected,
			wantStatusLast: StatusDISC,
		},
		{
			name:    "lompat tahap APPLIED langsung ke DISC ditolak",
			from:    StatusApplied,
			to:      StatusDISC,
			wantErr: ErrInvalidTransition,
		},
		{
			name:    "admin tidak bisa set WITHDRAW",
			from:    StatusPsikotest,
			to:      StatusWithdrawn,
			wantErr: ErrInvalidTransition,
		},
		{
			name:    "status terminal REJECTED tidak bisa diubah",
			from:    StatusRejected,
			to:      StatusPsikotest,
			wantErr: ErrTerminalStatus,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			gotLast, err := ResolveAdminTransition(tc.from, tc.to)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}

			if tc.wantNilLast {
				if gotLast != nil {
					t.Fatalf("status_last = %q, want nil", *gotLast)
				}
				return
			}

			if gotLast == nil || *gotLast != tc.wantStatusLast {
				t.Fatalf("status_last = %v, want %q", gotLast, tc.wantStatusLast)
			}
		})
	}
}

func TestResolveApplicantWithdraw(t *testing.T) {
	t.Parallel()

	last, err := ResolveApplicantWithdraw(StatusPsikotest)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if last == nil || *last != StatusPsikotest {
		t.Fatalf("status_last = %v, want %q", last, StatusPsikotest)
	}

	if _, err := ResolveApplicantWithdraw(StatusAccepted); !errors.Is(err, ErrTerminalStatus) {
		t.Fatalf("err = %v, want ErrTerminalStatus", err)
	}
	if _, err := ResolveApplicantWithdraw(StatusRejected); !errors.Is(err, ErrTerminalStatus) {
		t.Fatalf("err = %v, want ErrTerminalStatus", err)
	}
	if _, err := ResolveApplicantWithdraw(StatusWithdrawn); !errors.Is(err, ErrTerminalStatus) {
		t.Fatalf("err = %v, want ErrTerminalStatus", err)
	}
}
