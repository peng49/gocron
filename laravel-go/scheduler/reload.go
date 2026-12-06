package scheduler

import (
	"context"
	"log/slog"

	"go.laravel.com/db"

	"app/models"
)

// ReloadHostTasks re-registers every active task after a host changes.
func ReloadHostTasks(ctx context.Context) {
	tasks, err := db.Table("task").
		Where("status", "=", 1).
		Where("level", "=", 1).
		Get[models.Task](ctx)
	if err != nil {
		slog.Error("重载主机任务失败", "error", err)
		return
	}
	for _, task := range tasks {
		task.Hosts, _ = LoadHosts(ctx, task)
		Default.Add(task)
	}
}

// ReloadProjectTasks re-registers every active task in one project.
func ReloadProjectTasks(ctx context.Context, projectID int) {
	tasks, err := db.Table("task").
		Where("project_id", "=", projectID).
		Where("status", "=", 1).
		Where("level", "=", 1).
		Get[models.Task](ctx)
	if err != nil {
		slog.Error("重载项目任务失败", "project_id", projectID, "error", err)
		return
	}
	for _, task := range tasks {
		task.Hosts, _ = LoadHosts(ctx, task)
		Default.Add(task)
	}
}
