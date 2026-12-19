package application

import (
	"errors"
	"fmt"
)

const (
	StatusApplied   = "APPLIED"
	StatusPsikotest = "PSIKOTEST"
	StatusDISC      = "DISC"
	StatusKraepelin = "KRAEPELIN"
	StatusAccepted  = "ACCEPTED"
	StatusRejected  = "REJECTED"
	StatusWithdrawn = "WITHDRAW"
)

const (
	LogActorApplicant = "APPLICANT"
	LogActorAdmin     = "ADMIN"
	LogActorSystem    = "SYSTEM"
)

var (
	ErrInvalidTransition = errors.New("transisi status lamaran tidak valid")
	ErrTerminalStatus    = errors.New("status lamaran sudah final dan tidak dapat diubah")
)

var allowedAdminTransitions = map[string][]string{
	StatusApplied:   {StatusPsikotest, StatusRejected},
	StatusPsikotest: {StatusDISC, StatusRejected},
	StatusDISC:      {StatusKraepelin, StatusRejected},
	StatusKraepelin: {StatusAccepted, StatusRejected},
}

func IsTerminalStatus(status string) bool {
	return status == StatusAccepted || status == StatusRejected || status == StatusWithdrawn
}

func ResolveAdminTransition(fromStatus, toStatus string) (*string, error) {
	if IsTerminalStatus(fromStatus) {
		return nil, fmt.Errorf("%w: status saat ini %s", ErrTerminalStatus, fromStatus)
	}

	targets, ok := allowedAdminTransitions[fromStatus]
	if !ok {
		return nil, fmt.Errorf("%w: status asal %s tidak dikenali", ErrInvalidTransition, fromStatus)
	}

	allowed := false
	for _, target := range targets {
		if target == toStatus {
			allowed = true
			break
		}
	}
	if !allowed {
		return nil, fmt.Errorf("%w: tidak dapat berpindah dari %s ke %s", ErrInvalidTransition, fromStatus, toStatus)
	}

	if toStatus == StatusRejected {
		last := fromStatus
		return &last, nil
	}

	return nil, nil
}

func ResolveApplicantWithdraw(fromStatus string) (*string, error) {
	if IsTerminalStatus(fromStatus) {
		return nil, fmt.Errorf("%w: lamaran dengan status %s tidak dapat ditarik", ErrTerminalStatus, fromStatus)
	}

	last := fromStatus
	return &last, nil
}
