package task

import (
	"errors"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/api"
)

func Index(r *web.Request) *web.Response {
	page, pageSize, _ := api.Page(r)
	filter := models.TaskFilter{
		Page:      page,
		PageSize:  pageSize,
		Name:      api.QueryString(r, "name"),
		ProjectID: api.QueryInt(r, "project_id"),
		Protocol:  api.QueryInt(r, "protocol"),
		Tag:       api.QueryString(r, "tag"),
		Command:   api.QueryString(r, "command"),
		Status:    api.StatusFilter(r),
	}
	list, total, err := actions.ListTasks(r, filter)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", map[string]any{"total": total, "data": list})
}

func Detail(r *web.Request) *web.Response {
	task, err := actions.GetTask(r, api.PathInt(r, "id"))
	if errors.Is(err, models.ErrNotFound) {
		return api.Success("操作成功", nil)
	}
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", task)
}

func Store(r *web.Request) *web.Response {
	var form actions.TaskForm
	if err := r.BindInto(&form); err != nil {
		return api.CommonFailure("表单验证失败")
	}
	if err := actions.SaveTask(r, form); err != nil {
		return api.FailureFrom(err, "保存失败")
	}
	return api.Success("保存成功", nil)
}

func Remove(r *web.Request) *web.Response {
	if err := actions.RemoveTask(r, api.PathInt(r, "id")); err != nil {
		return api.FailureFrom(err, "操作失败")
	}
	return api.Success("操作成功", nil)
}

func Enable(r *web.Request) *web.Response  { return setStatus(r, 1) }
func Disable(r *web.Request) *web.Response { return setStatus(r, 0) }

func setStatus(r *web.Request, status int8) *web.Response {
	if err := actions.SetTaskStatus(r, api.PathInt(r, "id"), status); err != nil {
		return api.FailureFrom(err, "操作失败")
	}
	return api.Success("操作成功", nil)
}

func Run(r *web.Request) *web.Response {
	if err := actions.RunTask(r, api.PathInt(r, "id")); err != nil {
		return api.FailureFrom(err, "获取任务详情失败")
	}
	return api.Success("任务已开始运行, 请到任务日志中查看结果", nil)
}
