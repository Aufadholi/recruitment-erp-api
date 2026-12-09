package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func RegisterPublicRoutes(api huma.API, svc *Service) {
	huma.Register(api, huma.Operation{
		OperationID: "auth-login",
		Method:      http.MethodPost,
		Path:        "/login",
		Summary:     "Login internal ERP",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, in *LoginInput) (*LoginOutput, error) {
		res, err := svc.Login(ctx, in.Body.Email, in.Body.Password)
		if err != nil {
			switch {
			case errors.Is(err, ErrInvalidCredentials):
				return nil, huma.Error401Unauthorized("Invalid Email or Password Credentials")
			case errors.Is(err, ErrUserInactive):
				return nil, huma.Error403Forbidden("User is Inactive")
			default:
				return nil, huma.Error500InternalServerError("Internal Server Error")
			}
		}

		resp := &LoginOutput{}
		resp.Body.AccessToken = res.AccessToken
		resp.Body.TokenType = "Bearer"
		resp.Body.ExpiresAt = res.ExpiresAt
		resp.Body.User = res.User
		return resp, nil
	})
}

func RegisterProtectedRoutes(api huma.API, svc *Service) {
	huma.Register(api, huma.Operation{
		OperationID: "auth-me",
		Method:      http.MethodGet,
		Path:        "/me",
		Summary:     "Get current authenticated user",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, _ *struct{}) (*MeOutput, error) {
		claims, ok := ClaimsFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("unauthorized")
		}

		profile, err := svc.Me(ctx, claims.UserID)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load profile", err)
		}

		return &MeOutput{Body: profile}, nil
	})
}
