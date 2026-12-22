package auth

import (
	"net/http"
	"time"

	"github.com/google/uuid"
)

type LoginInput struct {
	Body struct {
		Email    string `json:"email" format:"email"`
		Password string `json:"password" minLength:"1"`
	}
}

type AdminRefreshInput struct {
	RefreshToken string `cookie:"erp_refresh_token" doc:"HttpOnly refresh token cookie"`
}

type UserProfile struct {
	ID          uuid.UUID `json:"id"`
	FullName    string    `json:"full_name"`
	Email       string    `json:"email"`
	RoleCode    string    `json:"role_code"`
	Permissions []string  `json:"permissions"`
}

type LoginOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
	Body      struct {
		AccessToken string      `json:"access_token"`
		TokenType   string      `json:"token_type" example:"Bearer"`
		ExpiresAt   time.Time   `json:"expires_at"`
		User        UserProfile `json:"user"`
	}
}

type AdminLogoutOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
}

type MeOutput struct {
	Body UserProfile
}
