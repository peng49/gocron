package install

import (
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/api"
)

func Status(r *web.Request) *web.Response {
	installed := false
	if n, err := db.Table("user").Count(r); err == nil && n > 0 {
		installed = true
	}
	return api.Success("", installed)
}
