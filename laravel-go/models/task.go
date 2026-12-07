package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

const (
	TaskTable     = "task"
	TaskHostTable = "task_host"
)

type TaskHost struct {
	ID     int `json:"id" db:"id"`
	TaskID int `json:"task_id" db:"task_id"`
	HostID int `json:"host_id" db:"host_id"`
}

func (TaskHost) TableName() string { return TaskHostTable }

type Task struct {
	ID               int        `json:"id" db:"id"`
	Name             string     `json:"name" db:"name"`
	Level            int        `json:"level" db:"level"`
	DependencyTaskID string     `json:"dependency_task_id" db:"dependency_task_id"`
	DependencyStatus int        `json:"dependency_status" db:"dependency_status"`
	Spec             string     `json:"spec" db:"spec"`
	Protocol         int        `json:"protocol" db:"protocol"`
	Command          string     `json:"command" db:"command"`
	HTTPMethod       int        `json:"http_method" db:"http_method"`
	Timeout          int        `json:"timeout" db:"timeout"`
	Multi            int8       `json:"multi" db:"multi"`
	RetryTimes       int8       `json:"retry_times" db:"retry_times"`
	RetryInterval    int16      `json:"retry_interval" db:"retry_interval"`
	NotifyStatus     int8       `json:"notify_status" db:"notify_status"`
	NotifyType       int8       `json:"notify_type" db:"notify_type"`
	NotifyReceiverID string     `json:"notify_receiver_id" db:"notify_receiver_id"`
	NotifyKeyword    string     `json:"notify_keyword" db:"notify_keyword"`
	Tag              string     `json:"tag" db:"tag"`
	Remark           string     `json:"remark" db:"remark"`
	Status           int8       `json:"status" db:"status"`
	ProjectID        int        `json:"project_id" db:"project_id"`
	CreatedAt        time.Time  `json:"created" db:"created"`
	DeletedAt        *time.Time `json:"deleted" db:"deleted"`
	Hosts            []Host     `json:"hosts" db:"-"`
	NextRunTime      time.Time  `json:"next_run_time" db:"-"`
}

func (Task) TableName() string { return TaskTable }

type TaskFilter struct {
	Page      int
	PageSize  int
	Name      string
	ProjectID int
	Protocol  int
	Tag       string
	Command   string
	Status    *int8
}

type CreatedRow struct {
	ProjectID int       `db:"project_id"`
	Created   time.Time `db:"created"`
}

func normalizePage(page, pageSize int) (int, int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 1000 {
		pageSize = 1000
	}
	return page, pageSize, (page - 1) * pageSize
}

func ListTasks(ctx context.Context, f TaskFilter) ([]Task, int, error) {
	_, pageSize, offset := normalizePage(f.Page, f.PageSize)
	q := db.Table(TaskTable)
	if f.Name != "" {
		q = q.WhereRaw("name LIKE ?", "%"+f.Name+"%")
	}
	if f.ProjectID > 0 {
		q = q.Where("project_id", "=", f.ProjectID)
	}
	if f.Protocol > 0 {
		q = q.Where("protocol", "=", f.Protocol)
	}
	if f.Tag != "" {
		q = q.Where("tag", "=", f.Tag)
	}
	if f.Command != "" {
		q = q.WhereRaw("command LIKE ?", "%"+f.Command+"%")
	}
	if f.Status != nil {
		q = q.Where("status", "=", *f.Status)
	}
	total, err := q.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	tasks, err := q.OrderByDesc("id").Limit(pageSize).Offset(offset).Get[Task](ctx)
	if tasks == nil {
		tasks = []Task{}
	}
	return tasks, total, err
}

func FindTask(ctx context.Context, id int) (Task, error) {
	rows, err := db.Table(TaskTable).Where("id", "=", id).Limit(1).Get[Task](ctx)
	if err != nil {
		return Task{}, err
	}
	if len(rows) == 0 {
		return Task{}, ErrNotFound
	}
	return rows[0], nil
}

func TaskNameExists(ctx context.Context, name string, excludeID int) (bool, error) {
	q := db.Table(TaskTable).Where("name", "=", name).Where("status", "=", 1)
	if excludeID > 0 {
		q = q.Where("id", "!=", excludeID)
	}
	n, err := q.Count(ctx)
	return n > 0, err
}

func InsertTask(ctx context.Context, task *Task) error {
	if task.Status == 0 {
		task.Status = 1
	}
	task.CreatedAt = time.Now()
	id, err := db.Table(TaskTable).InsertGetID(ctx, db.Values{
		"name":               task.Name,
		"level":              task.Level,
		"dependency_task_id": task.DependencyTaskID,
		"dependency_status":  task.DependencyStatus,
		"spec":               task.Spec,
		"protocol":           task.Protocol,
		"command":            task.Command,
		"http_method":        task.HTTPMethod,
		"timeout":            task.Timeout,
		"multi":              task.Multi,
		"retry_times":        task.RetryTimes,
		"retry_interval":     task.RetryInterval,
		"notify_status":      task.NotifyStatus,
		"notify_type":        task.NotifyType,
		"notify_receiver_id": task.NotifyReceiverID,
		"notify_keyword":     task.NotifyKeyword,
		"tag":                task.Tag,
		"remark":             task.Remark,
		"status":             task.Status,
		"project_id":         task.ProjectID,
		"created":            task.CreatedAt,
	})
	if err != nil {
		return err
	}
	task.ID = int(id)
	return nil
}

func UpdateTask(ctx context.Context, task *Task) error {
	_, err := db.Table(TaskTable).Where("id", "=", task.ID).Update(ctx, db.Values{
		"name":               task.Name,
		"level":              task.Level,
		"dependency_task_id": task.DependencyTaskID,
		"dependency_status":  task.DependencyStatus,
		"spec":               task.Spec,
		"protocol":           task.Protocol,
		"command":            task.Command,
		"http_method":        task.HTTPMethod,
		"timeout":            task.Timeout,
		"multi":              task.Multi,
		"retry_times":        task.RetryTimes,
		"retry_interval":     task.RetryInterval,
		"notify_status":      task.NotifyStatus,
		"notify_type":        task.NotifyType,
		"notify_receiver_id": task.NotifyReceiverID,
		"notify_keyword":     task.NotifyKeyword,
		"tag":                task.Tag,
		"remark":             task.Remark,
		"project_id":         task.ProjectID,
	})
	return err
}

func DeleteTask(ctx context.Context, id int) error {
	_, err := db.Table(TaskTable).Where("id", "=", id).Delete(ctx)
	return err
}

func SetTaskStatus(ctx context.Context, id int, status int8) error {
	_, err := db.Table(TaskTable).Where("id", "=", id).Update(ctx, db.Values{"status": status})
	return err
}

func ActiveTasks(ctx context.Context) ([]Task, error) {
	return db.Table(TaskTable).
		Where("status", "=", 1).
		Where("level", "=", 1).
		OrderBy("id").
		Get[Task](ctx)
}

func ActiveTasksByProject(ctx context.Context, projectID int) ([]Task, error) {
	return db.Table(TaskTable).
		Where("project_id", "=", projectID).
		Where("status", "=", 1).
		Where("level", "=", 1).
		OrderBy("id").
		Get[Task](ctx)
}

func ChildTasks(ctx context.Context, ids []int) ([]Task, error) {
	if len(ids) == 0 {
		return []Task{}, nil
	}
	return db.Table(TaskTable).
		Where("level", "=", 2).
		WhereIn("id", ids).
		Get[Task](ctx)
}

func TasksByIDs(ctx context.Context, ids []int) ([]Task, error) {
	if len(ids) == 0 {
		return []Task{}, nil
	}
	return db.Table(TaskTable).WhereIn("id", ids).Get[Task](ctx)
}

func CountTasks(ctx context.Context) (int, error) {
	return db.Table(TaskTable).Count(ctx)
}

func TasksCreatedSince(ctx context.Context, since time.Time) ([]CreatedRow, error) {
	rows, err := db.Table(TaskTable).
		Select("project_id", "created").
		Where("created", ">", since).
		Get[CreatedRow](ctx)
	if rows == nil {
		rows = []CreatedRow{}
	}
	return rows, err
}

func ReplaceTaskHosts(ctx context.Context, taskID int, hostIDs []int) error {
	if _, err := db.Table(TaskHostTable).Where("task_id", "=", taskID).Delete(ctx); err != nil {
		return err
	}
	if len(hostIDs) == 0 {
		return nil
	}
	rows := make([]db.Values, 0, len(hostIDs))
	for _, hostID := range hostIDs {
		rows = append(rows, db.Values{
			"task_id": taskID,
			"host_id": hostID,
		})
	}
	return db.Table(TaskHostTable).Insert(ctx, rows...)
}

func TaskHosts(ctx context.Context, taskID int) ([]Host, error) {
	rows, err := db.Table(TaskHostTable).Where("task_id", "=", taskID).Get[TaskHost](ctx)
	if err != nil || len(rows) == 0 {
		return []Host{}, err
	}
	ids := make([]int, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.HostID)
	}
	return HostsByIDs(ctx, ids)
}

func TaskHostsForTasks(ctx context.Context, taskIDs []int) (map[int][]Host, error) {
	out := make(map[int][]Host, len(taskIDs))
	if len(taskIDs) == 0 {
		return out, nil
	}
	rows, err := db.Table(TaskHostTable).WhereIn("task_id", taskIDs).Get[TaskHost](ctx)
	if err != nil {
		return nil, err
	}
	hostIDs := make([]int, 0, len(rows))
	for _, row := range rows {
		hostIDs = append(hostIDs, row.HostID)
	}
	hosts, err := HostsByIDs(ctx, hostIDs)
	if err != nil {
		return nil, err
	}
	hostMap := make(map[int]Host, len(hosts))
	for _, host := range hosts {
		hostMap[host.ID] = host
	}
	for _, row := range rows {
		if host, ok := hostMap[row.HostID]; ok {
			out[row.TaskID] = append(out[row.TaskID], host)
		}
	}
	return out, nil
}

func TaskHostCount(ctx context.Context, hostID int) (int, error) {
	return db.Table(TaskHostTable).Where("host_id", "=", hostID).Count(ctx)
}

func DeleteTaskHosts(ctx context.Context, taskID int) error {
	_, err := db.Table(TaskHostTable).Where("task_id", "=", taskID).Delete(ctx)
	return err
}
