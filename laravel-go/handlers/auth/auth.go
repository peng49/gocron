package auth

import (
	"go.laravel.com/web"

	"app/actions"
	"app/support/api"
	authsvc "app/support/auth"
)

func Login(r *web.Request) *web.Response {
	var form actions.LoginForm
	if err := r.BindInto(&form); err != nil {
		return api.CommonFailure("用户名、密码不能为空")
	}
	result, err := actions.Login(r, form, r.IP())
	if err != nil {
		return api.FailureFrom(err, "认证失败")
	}
	return api.Success("操作成功", result)
}

func UpdateMyPassword(r *web.Request) *web.Response {
	claims := authsvc.From(r.Context())
	if claims == nil {
		return api.Failure(api.CodeAuth, "认证失败")
	}
	err := actions.ChangePassword(
		r,
		claims.UID,
		api.QueryString(r, "old_password"),
		api.QueryString(r, "new_password"),
		api.QueryString(r, "confirm_new_password"),
	)
	if err != nil {
		return api.FailureFrom(err, "修改失败")
	}
	return api.Success("修改成功", nil)
}
