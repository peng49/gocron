package bootstrap

import (
	"log/slog"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/api"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Views:      resources.Views,
		Drivers:    []db.Driver{mysql.Driver, sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,
		Commands:   commands.All,
		Schedule:   commands.Schedule,
		Listeners:  listeners.All,
		Jobs:       jobs.All,
		Services:   laravel.BuildServices(services.New),
		Errors: web.Errors{
			Render: renderError,
		},
	}
}

// renderError keeps the JSON envelope the legacy frontend expects.
func renderError(r *web.Request, err error) *web.Response {
	slog.ErrorContext(r, "未处理的服务端错误", "method", r.Method, "path", r.URL.Path, "error", err)
	return api.Failure(api.CodeServer, "服务器内部错误, 请稍后再试")
}
