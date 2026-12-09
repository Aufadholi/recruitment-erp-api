package auth

import (
	"time"

	"github.com/google/uuid"
)

type LoginInput struct {
	Body struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required"`
	}
}

type UserProfile struct {
	ID          uuid.UUID `json:"id"`
	FullName    string    `json:"full_name"`
	Email       string    `json:"email"`
	RoleCode    string    `json:"role_code"`
	Permissions []string  `json:"permissions"`
}

type LoginOutput struct {
	Body struct {
		AccessToken string      `json:"access_token"`
		TokenType   string      `json:"token_type" example:"Bearer"`
		ExpiresAt   time.Time   `json:"expires_at"`
		User        UserProfile `json:"user"`
	}
}

type MeOutput struct {
	Body UserProfile
}
