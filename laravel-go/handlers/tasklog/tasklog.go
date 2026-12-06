package tasklog

import (
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/api"
	"app/models"
	"app/rpc"
	"app/scheduler"
)

func Index(r *web.Request) *web.Response {
	_, pageSize, offset := api.Page(r)
	q := db.Table("task_log")
	if taskID := api.QueryInt(r, "task_id"); taskID > 0 {
		q = q.Where("task_id", "=", taskID)
	}
	if protocol := api.QueryInt(r, "protocol"); protocol > 0 {
		q = q.Where("protocol", "=", protocol)
	}
	if status := api.ClampStatusFilter(r); status >= 0 {
		q = q.Where("status", "=", status)
	}
	total, _ := q.Count(r)
	logs, err := q.OrderByDesc("id").Limit(pageSize).Offset(offset).Get[models.TaskLog](r)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	now := time.Now()
	for i := range logs {
		end := now
		if logs[i].EndTime != nil && !logs[i].EndTime.IsZero() && logs[i].Status != models.Running {
			end = *logs[i].EndTime
		}
		if !logs[i].StartTime.IsZero() {
			logs[i].TotalTime = int(end.Sub(logs[i].StartTime).Seconds())
		}
	}
	return api.Success("操作成功", map[string]any{"total": total, "data": logs})
}

type clearForm struct {
	TaskID   string `json:"task_id"`
	Status   string `json:"status"`
	Protocol string `json:"protocol"`
}

func Clear(r *web.Request) *web.Response {
	var form clearForm
	_ = r.BindInto(&form)
	q := db.Table("task_log")
	if strings.TrimSpace(form.TaskID) != "" {
		q = q.Where("task_id", "=", form.TaskID)
	}
	if strings.TrimSpace(form.Status) != "" {
		if status, err := strconv.Atoi(form.Status); err == nil {
			q = q.Where("status", "=", status-1)
		}
	}
	if strings.TrimSpace(form.Protocol) != "" {
		q = q.Where("protocol", "=", form.Protocol)
	}
	if _, err := q.Delete(r); err != nil {
		return api.CommonFailure("操作失败")
	}
	return api.Success("操作成功", nil)
}

func Stop(r *web.Request) *web.Response {
	logID := int64(api.QueryInt(r, "id"))
	if logID <= 0 {
		return api.CommonFailure("参数错误")
	}
	taskID := api.QueryInt(r, "task_id")
	task, err := scheduler.LoadTask(r, taskID)
	if err != nil || task.ID == 0 {
		return api.CommonFailure("获取任务信息失败")
	}
	if task.Protocol != 2 {
		return api.CommonFailure("仅支持SHELL任务手动停止")
	}
	if len(task.Hosts) == 0 {
		return api.CommonFailure("任务节点列表为空")
	}
	for _, host := range task.Hosts {
		rpc.Stop(host.Name, host.Port, logID)
	}
	return api.Success("已执行停止操作, 请等待任务退出", nil)
}

func Remove(r *web.Request) *web.Response {
	month := api.PathInt(r, "id")
	if month < 1 || month > 12 {
		return api.CommonFailure("参数取值范围1-12")
	}
	before := time.Now().AddDate(0, -month, 0)
	if _, err := db.Table("task_log").Where("start_time", "<=", before).Delete(r); err != nil {
		return api.CommonFailure("删除失败")
	}
	return api.Success("删除成功", nil)
}
