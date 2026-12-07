package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

const TaskLogTable = "task_log"

type TaskLog struct {
	ID         int64      `json:"id" db:"id"`
	TaskID     int        `json:"task_id" db:"task_id"`
	Name       string     `json:"name" db:"name"`
	Spec       string     `json:"spec" db:"spec"`
	Protocol   int        `json:"protocol" db:"protocol"`
	Command    string     `json:"command" db:"command"`
	Timeout    int        `json:"timeout" db:"timeout"`
	RetryTimes int8       `json:"retry_times" db:"retry_times"`
	Hostname   string     `json:"hostname" db:"hostname"`
	StartTime  time.Time  `json:"start_time" db:"start_time"`
	EndTime    *time.Time `json:"end_time" db:"end_time"`
	Status     int8       `json:"status" db:"status"`
	Result     string     `json:"result" db:"result"`
	TotalTime  int        `json:"total_time" db:"-"`
}

func (TaskLog) TableName() string { return TaskLogTable }

type TaskLogFilter struct {
	Page     int
	PageSize int
	TaskID   int
	Protocol int
	Status   *int8
}

func ListTaskLogs(ctx context.Context, f TaskLogFilter) ([]TaskLog, int, error) {
	_, pageSize, offset := normalizePage(f.Page, f.PageSize)
	q := db.Table(TaskLogTable)
	if f.TaskID > 0 {
		q = q.Where("task_id", "=", f.TaskID)
	}
	if f.Protocol > 0 {
		q = q.Where("protocol", "=", f.Protocol)
	}
	if f.Status != nil {
		q = q.Where("status", "=", *f.Status)
	}
	total, err := q.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	logs, err := q.OrderByDesc("id").Limit(pageSize).Offset(offset).Get[TaskLog](ctx)
	if logs == nil {
		logs = []TaskLog{}
	}
	return logs, total, err
}

func CreateTaskLog(ctx context.Context, log *TaskLog) (int64, error) {
	if log.StartTime.IsZero() {
		log.StartTime = time.Now()
	}
	id, err := db.Table(TaskLogTable).InsertGetID(ctx, db.Values{
		"task_id":     log.TaskID,
		"name":        log.Name,
		"spec":        log.Spec,
		"protocol":    log.Protocol,
		"command":     log.Command,
		"timeout":     log.Timeout,
		"retry_times": log.RetryTimes,
		"hostname":    log.Hostname,
		"start_time":  log.StartTime,
		"status":      log.Status,
		"result":      log.Result,
	})
	if err != nil {
		return 0, err
	}
	log.ID = id
	return id, nil
}

func UpdateTaskLog(ctx context.Context, id int64, status int8, result string, retries int8, endTime time.Time) error {
	_, err := db.Table(TaskLogTable).Where("id", "=", id).Update(ctx, db.Values{
		"status":      status,
		"result":      result,
		"retry_times": retries,
		"end_time":    endTime,
	})
	return err
}

func ClearTaskLogs(ctx context.Context, f TaskLogFilter) error {
	q := db.Table(TaskLogTable)
	if f.TaskID > 0 {
		q = q.Where("task_id", "=", f.TaskID)
	}
	if f.Protocol > 0 {
		q = q.Where("protocol", "=", f.Protocol)
	}
	if f.Status != nil {
		q = q.Where("status", "=", *f.Status)
	}
	_, err := q.Delete(ctx)
	return err
}

func DeleteTaskLogsBefore(ctx context.Context, before time.Time) (int64, error) {
	return db.Table(TaskLogTable).Where("start_time", "<=", before).Delete(ctx)
}
