package dashboard

import (
	"go.laravel.com/web"

	"app/actions"
	"app/support/api"
)

func Index(r *web.Request) *web.Response {
	return api.Success("操作成功", actions.Dashboard(r))
}
