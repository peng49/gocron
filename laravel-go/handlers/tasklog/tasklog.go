package tasklog

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/api"
)

func Index(r *web.Request) *web.Response {
	page, pageSize, _ := api.Page(r)
	filter := models.TaskLogFilter{
		Page:     page,
		PageSize: pageSize,
		TaskID:   api.QueryInt(r, "task_id"),
		Protocol: api.QueryInt(r, "protocol"),
		Status:   api.StatusFilter(r),
	}
	list, total, err := actions.ListTaskLogs(r, filter)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", map[string]any{"total": total, "data": list})
}

func Clear(r *web.Request) *web.Response {
	var form actions.ClearTaskLogForm
	_ = r.BindInto(&form)
	if err := actions.ClearTaskLogs(r, form); err != nil {
		return api.FailureFrom(err, "操作失败")
	}
	return api.Success("操作成功", nil)
}

func Stop(r *web.Request) *web.Response {
	logID := int64(api.QueryInt(r, "id"))
	taskID := api.QueryInt(r, "task_id")
	if err := actions.StopTaskLog(r, logID, taskID); err != nil {
		return api.FailureFrom(err, "停止失败")
	}
	return api.Success("已执行停止操作, 请等待任务退出", nil)
}

func Remove(r *web.Request) *web.Response {
	if err := actions.RemoveTaskLogs(r, api.PathInt(r, "id")); err != nil {
		return api.FailureFrom(err, "删除失败")
	}
	return api.Success("删除成功", nil)
}
