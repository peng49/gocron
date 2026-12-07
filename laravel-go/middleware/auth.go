package middleware

import (
	"go.laravel.com/web"

	"app/services"
	"app/support/api"
	authsvc "app/support/auth"
)

// Auth validates the Auth-Token header used by the existing frontend.
type Auth struct{}

func (Auth) Handle(r *web.Request, next web.Next) *web.Response {
	token := r.Header.Get("Auth-Token")
	if token == "" {
		return api.Failure(api.CodeAuth, "认证失败")
	}
	secret := ""
	if svc := services.From(r); svc != nil {
		secret = svc.AuthSecret
	}
	claims, err := authsvc.Parse(token, secret)
	if err != nil {
		return api.Failure(api.CodeAuth, "认证失败")
	}
	return next(r.WithContext(authsvc.WithClaims(r.Context(), claims)))
}

// RequireAdmin blocks non-admin users from management endpoints.
type RequireAdmin struct{}

func (RequireAdmin) Handle(r *web.Request, next web.Next) *web.Response {
	claims := authsvc.From(r.Context())
	if claims == nil || claims.IsAdmin == 0 {
		return api.Failure(api.CodeUnauthorized, "您无权限访问")
	}
	return next(r)
}
