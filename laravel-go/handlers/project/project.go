package project

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/api"
	authsvc "app/support/auth"
)

func Index(r *web.Request) *web.Response {
	page, pageSize, _ := api.Page(r)
	filter := models.ProjectFilter{
		Page:     page,
		PageSize: pageSize,
		Name:     api.QueryString(r, "name"),
	}
	list, total, err := actions.ListProjects(r, filter)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("加载成功", map[string]any{"total": total, "projects": list})
}

func All(r *web.Request) *web.Response {
	list, err := actions.AllProjects(r)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("成功", map[string]any{"projects": list})
}

func Store(r *web.Request) *web.Response {
	var form actions.ProjectForm
	if err := r.BindInto(&form); err != nil {
		return api.CommonFailure("表单验证失败")
	}
	claims := authsvc.From(r.Context())
	if claims == nil {
		return api.Failure(api.CodeAuth, "认证失败")
	}
	if err := actions.SaveProject(r, form, claims.UID); err != nil {
		return api.FailureFrom(err, "操作失败")
	}
	return api.Success("操作成功", nil)
}
