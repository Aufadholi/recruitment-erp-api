package auth

import (
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

func requireActor(api huma.API, tm *TokenManager, expected ActorType) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		authHeader := ctx.Header("Authorization")
		rawToken, found := strings.CutPrefix(authHeader, "Bearer ")
		if !found || strings.TrimSpace(rawToken) == "" {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "missing or invalid Authorization header")
			return
		}

		claims, err := tm.Parse(rawToken)
		if err != nil {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "Invalid or Expired Token")
			return
		}

		if claims.ActorType != expected {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, "forbidden: invalid actor scope")
			return
		}

		ctx = huma.WithValue(ctx, claimsContextKey, claims)
		next(ctx)
	}
}

func RequiredAuth(api huma.API, tm *TokenManager) func(ctx huma.Context, next func(huma.Context)) {
	return requireActor(api, tm, ActorAdmin)
}

func RequiredApplicantAuth(api huma.API, tm *TokenManager) func(ctx huma.Context, next func(huma.Context)) {
	return requireActor(api, tm, ActorApplicant)
}

func RequiredPermission(api huma.API, perm string) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		claims, ok := ClaimsFromContext(ctx.Context())
		if !ok {
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "unauthorized")
			return
		}

		if !claims.HasPermission(perm) {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, "forbidden: missing permission "+perm)
			return
		}

		next(ctx)
	}
}
