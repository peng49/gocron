package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// Services holds dependencies shared by handlers, middleware, and jobs.
type Services struct {
	AuthSecret string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		AuthSecret: env.String("AUTH_SECRET", "gocron-dev-secret-change-me"),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
