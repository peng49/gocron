package actions

import (
	"context"
	"strconv"
	"strings"
	"time"

	"app/models"
	"app/support/rpc"
	"app/support/scheduler"
)

type ClearTaskLogForm struct {
	TaskID   string `json:"task_id"`
	Status   string `json:"status"`
	Protocol string `json:"protocol"`
}

func ListTaskLogs(ctx context.Context, filter models.TaskLogFilter) ([]models.TaskLog, int, error) {
	logs, total, err := models.ListTaskLogs(ctx, filter)
	if err != nil {
		return nil, 0, err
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
	return logs, total, nil
}

func ClearTaskLogs(ctx context.Context, form ClearTaskLogForm) error {
	filter := models.TaskLogFilter{}
	if value := strings.TrimSpace(form.TaskID); value != "" {
		id, err := strconv.Atoi(value)
		if err != nil {
			return invalid("参数错误")
		}
		filter.TaskID = id
	}
	if value := strings.TrimSpace(form.Status); value != "" {
		status, err := strconv.Atoi(value)
		if err != nil {
			return invalid("参数错误")
		}
		status--
		converted := int8(status)
		filter.Status = &converted
	}
	if value := strings.TrimSpace(form.Protocol); value != "" {
		protocol, err := strconv.Atoi(value)
		if err != nil {
			return invalid("参数错误")
		}
		filter.Protocol = protocol
	}
	return models.ClearTaskLogs(ctx, filter)
}

func StopTaskLog(ctx context.Context, logID int64, taskID int) error {
	if logID <= 0 {
		return invalid("参数错误")
	}
	task, err := scheduler.LoadTask(ctx, taskID)
	if err != nil || task.ID == 0 {
		return invalid("获取任务信息失败")
	}
	if task.Protocol != 2 {
		return invalid("仅支持SHELL任务手动停止")
	}
	if len(task.Hosts) == 0 {
		return invalid("任务节点列表为空")
	}
	for _, host := range task.Hosts {
		rpc.Stop(host.Name, host.Port, logID)
	}
	return nil
}

func RemoveTaskLogs(ctx context.Context, month int) error {
	if month < 1 || month > 12 {
		return invalid("参数取值范围1-12")
	}
	before := time.Now().AddDate(0, -month, 0)
	_, err := models.DeleteTaskLogsBefore(ctx, before)
	return err
}
