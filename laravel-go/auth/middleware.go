package auth

import (
	"go.laravel.com/web"

	"app/api"
	"app/services"
)

// Middleware validates the Auth-Token header used by the existing frontend.
type Middleware struct{}

func (Middleware) Handle(r *web.Request, next web.Next) *web.Response {
	token := r.Header.Get("Auth-Token")
	if token == "" {
		return api.Failure(api.CodeAuth, "认证失败")
	}
	secret := ""
	if svc := services.From(r); svc != nil {
		secret = svc.AuthSecret
	}
	claims, err := Parse(token, secret)
	if err != nil {
		return api.Failure(api.CodeAuth, "认证失败")
	}
	return next(r.WithContext(WithClaims(r.Context(), claims)))
}

// RequireAdmin blocks non-admin users from management endpoints.
type RequireAdmin struct{}

func (RequireAdmin) Handle(r *web.Request, next web.Next) *web.Response {
	claims := From(r.Context())
	if claims == nil || claims.IsAdmin == 0 {
		return api.Failure(api.CodeUnauthorized, "您无权限访问")
	}
	return next(r)
}
