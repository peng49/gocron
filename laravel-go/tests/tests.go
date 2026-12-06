package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

// New builds the application from the same bootstrap.Options that main uses.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":           "testing",
			"APP_DEBUG":         "true",
			"DATABASE_URL":      "sqlite::memory:",
			"CACHE_STORE":       "memory",
			"SESSION_DRIVER":    "memory",
			"QUEUE_CONNECTION":  "sync",
			"OTEL_SDK_DISABLED": "true",
		}),
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
