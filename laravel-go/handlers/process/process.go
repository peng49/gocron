package process

import (
	"errors"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/api"
)

func Index(r *web.Request) *web.Response {
	page, pageSize, _ := api.Page(r)
	filter := models.ProcessFilter{
		Page:      page,
		PageSize:  pageSize,
		Name:      api.QueryString(r, "name"),
		ProjectID: api.QueryInt(r, "project_id"),
		Status:    api.StatusFilter(r),
	}
	list, total, err := actions.ListProcesses(r, filter)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", map[string]any{"total": total, "data": list})
}

func Get(r *web.Request) *web.Response {
	process, err := actions.GetProcess(r, api.PathInt(r, "id"))
	if errors.Is(err, models.ErrNotFound) {
		return api.CommonFailure("进程不存在")
	}
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", process)
}

func Store(r *web.Request) *web.Response {
	var form actions.ProcessForm
	if err := r.BindInto(&form); err != nil {
		return api.CommonFailure("表单验证失败")
	}
	if err := actions.SaveProcess(r, form); err != nil {
		return api.FailureFrom(err, "保存失败")
	}
	return api.Success("保存成功", nil)
}

func Start(r *web.Request) *web.Response {
	if err := actions.StartProcess(r, api.PathInt(r, "id")); err != nil {
		return api.FailureFrom(err, "启动失败")
	}
	return api.Success("操作成功", nil)
}

func Stop(r *web.Request) *web.Response {
	if err := actions.StopProcess(r, api.PathInt(r, "id")); err != nil {
		return api.FailureFrom(err, "停止失败")
	}
	return api.Success("操作成功", nil)
}

func Restart(r *web.Request) *web.Response {
	if err := actions.RestartProcess(r, api.PathInt(r, "id")); err != nil {
		return api.FailureFrom(err, "操作失败")
	}
	return api.Success("操作成功", nil)
}

func Enable(r *web.Request) *web.Response {
	if err := actions.EnableProcess(r, api.PathInt(r, "id")); err != nil {
		return api.FailureFrom(err, "操作失败")
	}
	return api.Success("操作成功", nil)
}

func Disable(r *web.Request) *web.Response {
	if err := actions.DisableProcess(r, api.PathInt(r, "id")); err != nil {
		return api.FailureFrom(err, "操作失败")
	}
	return api.Success("操作成功", nil)
}
