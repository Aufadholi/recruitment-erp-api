package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func RegisterPublicRoutes(api huma.API, svc *Service, cookieCfg CookieConfig) {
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

		resp := &LoginOutput{
			SetCookie: cookieCfg.BuildRefreshCookie(
				AdminRefreshCookieName,
				AdminRefreshCookiePath,
				res.RefreshToken,
				res.RefreshTTL,
			),
		}
		resp.Body.AccessToken = res.AccessToken
		resp.Body.TokenType = "Bearer"
		resp.Body.ExpiresAt = res.ExpiresAt
		resp.Body.User = res.User
		return resp, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "auth-refresh",
		Method:      http.MethodPost,
		Path:        "/refresh",
		Summary:     "Rotate refresh token cookie and issue new access token",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, in *AdminRefreshInput) (*LoginOutput, error) {
		res, err := svc.Refresh(ctx, in.RefreshToken)
		if err != nil {
			switch {
			case errors.Is(err, ErrInvalidRefreshToken), errors.Is(err, ErrRefreshTokenReused):
				return nil, huma.Error401Unauthorized(err.Error())
			case errors.Is(err, ErrUserInactive):
				return nil, huma.Error403Forbidden("User is Inactive")
			default:
				return nil, huma.Error500InternalServerError("Internal Server Error")
			}
		}

		resp := &LoginOutput{
			SetCookie: cookieCfg.BuildRefreshCookie(
				AdminRefreshCookieName,
				AdminRefreshCookiePath,
				res.RefreshToken,
				res.RefreshTTL,
			),
		}
		resp.Body.AccessToken = res.AccessToken
		resp.Body.TokenType = "Bearer"
		resp.Body.ExpiresAt = res.ExpiresAt
		resp.Body.User = res.User
		return resp, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "auth-logout",
		Method:        http.MethodPost,
		Path:          "/logout",
		Summary:       "Revoke refresh token and clear auth cookie",
		DefaultStatus: http.StatusNoContent,
		Tags:          []string{"Auth"},
	}, func(ctx context.Context, in *AdminRefreshInput) (*AdminLogoutOutput, error) {
		if err := svc.Logout(ctx, in.RefreshToken); err != nil {
			return nil, huma.Error500InternalServerError("Internal Server Error")
		}

		return &AdminLogoutOutput{
			SetCookie: cookieCfg.ClearRefreshCookie(AdminRefreshCookieName, AdminRefreshCookiePath),
		}, nil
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
