package user

import (
	"errors"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/api"
)

func Index(r *web.Request) *web.Response {
	page, pageSize, _ := api.Page(r)
	list, total, err := models.ListUsers(r, models.UserFilter{Page: page, PageSize: pageSize})
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", map[string]any{"total": total, "data": list})
}

func Detail(r *web.Request) *web.Response {
	user, err := models.FindUser(r, api.PathInt(r, "id"))
	if errors.Is(err, models.ErrNotFound) {
		return api.Success("操作成功", nil)
	}
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", user)
}

func Store(r *web.Request) *web.Response {
	var form actions.UserForm
	if err := r.BindInto(&form); err != nil {
		return api.CommonFailure("表单验证失败")
	}
	fallback := "修改失败"
	if form.ID == 0 {
		fallback = "添加失败"
	}
	if err := actions.SaveUser(r, form); err != nil {
		return api.FailureFrom(err, fallback)
	}
	return api.Success("保存成功", nil)
}

func Remove(r *web.Request) *web.Response {
	if err := actions.RemoveUser(r, api.PathInt(r, "id")); err != nil {
		return api.FailureFrom(err, "操作失败")
	}
	return api.Success("操作成功", nil)
}

func Enable(r *web.Request) *web.Response  { return setStatus(r, 1) }
func Disable(r *web.Request) *web.Response { return setStatus(r, 0) }

func setStatus(r *web.Request, status int8) *web.Response {
	if err := actions.SetUserStatus(r, api.PathInt(r, "id"), status); err != nil {
		return api.FailureFrom(err, "操作失败")
	}
	return api.Success("操作成功", nil)
}

func UpdatePassword(r *web.Request) *web.Response {
	newPassword := api.QueryString(r, "new_password")
	confirm := api.QueryString(r, "confirm_new_password")
	if err := actions.UpdateUserPassword(r, api.PathInt(r, "id"), newPassword, confirm); err != nil {
		return api.FailureFrom(err, "修改失败")
	}
	return api.Success("修改成功", nil)
}
