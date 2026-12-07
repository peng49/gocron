package install

import (
	"go.laravel.com/web"

	"app/models"
	"app/support/api"
)

func Status(r *web.Request) *web.Response {
	installed := false
	if n, err := models.CountUsers(r); err == nil && n > 0 {
		installed = true
	}
	return api.Success("", installed)
}
