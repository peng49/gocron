package host

import (
	"errors"
	"fmt"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/api"
)

func Index(r *web.Request) *web.Response {
	page, pageSize, _ := api.Page(r)
	filter := models.HostFilter{
		Page:     page,
		PageSize: pageSize,
		Name:     api.QueryString(r, "name"),
		ID:       api.QueryInt(r, "id"),
	}
	list, total, err := models.ListHosts(r, filter)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", map[string]any{"total": total, "data": list})
}

func All(r *web.Request) *web.Response {
	list, err := models.AllHosts(r)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", list)
}

func Detail(r *web.Request) *web.Response {
	host, err := models.FindHost(r, api.PathInt(r, "id"))
	if errors.Is(err, models.ErrNotFound) {
		return api.Success("操作成功", nil)
	}
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", host)
}

func Store(r *web.Request) *web.Response {
	var form actions.HostForm
	if err := r.BindInto(&form); err != nil {
		return api.CommonFailure("表单验证失败")
	}
	if err := actions.SaveHost(r, form); err != nil {
		return api.FailureFrom(err, "保存失败")
	}
	return api.Success("保存成功", nil)
}

func Remove(r *web.Request) *web.Response {
	if err := actions.RemoveHost(r, api.PathInt(r, "id")); err != nil {
		return api.FailureFrom(err, "操作失败")
	}
	return api.Success("操作成功", nil)
}

func Ping(r *web.Request) *web.Response {
	output, err := actions.PingHost(r, api.PathInt(r, "id"))
	if err != nil {
		return api.CommonFailure(fmt.Sprintf("连接失败-%s %s", err.Error(), output))
	}
	return api.Success("连接成功", nil)
}
