package actions

import (
	"context"
	"strconv"
	"strings"

	"github.com/robfig/cron/v3"
	"go.laravel.com/db"

	"app/models"
	"app/support/scheduler"
)

type TaskForm struct {
	ID               int    `json:"id"`
	Level            int    `json:"level"`
	DependencyStatus int    `json:"dependency_status"`
	DependencyTaskID string `json:"dependency_task_id"`
	Name             string `json:"name"`
	Spec             string `json:"spec"`
	Protocol         int    `json:"protocol"`
	Command          string `json:"command"`
	HTTPMethod       int    `json:"http_method"`
	Timeout          int    `json:"timeout"`
	Multi            int8   `json:"multi"`
	RetryTimes       int8   `json:"retry_times"`
	RetryInterval    int16  `json:"retry_interval"`
	ProjectID        int    `json:"project_id"`
	HostID           string `json:"host_id"`
	Tag              string `json:"tag"`
	Remark           string `json:"remark"`
	NotifyStatus     int8   `json:"notify_status"`
	NotifyType       int8   `json:"notify_type"`
	NotifyReceiverID string `json:"notify_receiver_id"`
	NotifyKeyword    string `json:"notify_keyword"`
}

func ListTasks(ctx context.Context, filter models.TaskFilter) ([]models.Task, int, error) {
	tasks, total, err := models.ListTasks(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	ids := make([]int, 0, len(tasks))
	for _, task := range tasks {
		ids = append(ids, task.ID)
	}
	hostMap, err := models.TaskHostsForTasks(ctx, ids)
	if err != nil {
		return nil, 0, err
	}

	fallbackProjects := make([]int, 0, len(tasks))
	for _, task := range tasks {
		if len(hostMap[task.ID]) == 0 && task.ProjectID > 0 {
			fallbackProjects = append(fallbackProjects, task.ProjectID)
		}
	}
	projectHostMap, err := models.ProjectHostsForProjects(ctx, fallbackProjects)
	if err != nil {
		return nil, 0, err
	}

	for i := range tasks {
		hosts := hostMap[tasks[i].ID]
		if len(hosts) == 0 {
			hosts = projectHostMap[tasks[i].ProjectID]
		}
		if hosts == nil {
			hosts = []models.Host{}
		}
		tasks[i].Hosts = hosts
		tasks[i].NextRunTime = scheduler.NextRunForSpec(tasks[i].Spec)
	}
	return tasks, total, nil
}

func GetTask(ctx context.Context, id int) (models.Task, error) {
	task, err := models.FindTask(ctx, id)
	if err != nil {
		return models.Task{}, err
	}
	task.Hosts = loadTaskHosts(ctx, task)
	task.NextRunTime = scheduler.NextRunForSpec(task.Spec)
	return task, nil
}

func SaveTask(ctx context.Context, form TaskForm) error {
	task, err := buildTask(form)
	if err != nil {
		return err
	}

	exists, err := models.TaskNameExists(ctx, task.Name, task.ID)
	if err != nil {
		return err
	}
	if exists {
		return invalid("任务名称已存在")
	}

	hostIDs := splitInts(form.HostID)
	if task.Protocol != 2 {
		hostIDs = nil
	}

	if err := db.Transaction(ctx, func(ctx context.Context) error {
		if task.ID == 0 {
			if err := models.InsertTask(ctx, &task); err != nil {
				return err
			}
		} else if err := models.UpdateTask(ctx, &task); err != nil {
			return err
		}
		return models.ReplaceTaskHosts(ctx, task.ID, hostIDs)
	}); err != nil {
		return err
	}

	saved, err := models.FindTask(ctx, task.ID)
	if err != nil {
		return err
	}
	saved.Hosts = loadTaskHosts(ctx, saved)
	scheduler.Default.Add(saved)
	return nil
}

func RemoveTask(ctx context.Context, id int) error {
	if err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := models.DeleteTaskHosts(ctx, id); err != nil {
			return err
		}
		return models.DeleteTask(ctx, id)
	}); err != nil {
		return err
	}
	scheduler.Default.Remove(id)
	return nil
}

func SetTaskStatus(ctx context.Context, id int, status int8) error {
	if err := models.SetTaskStatus(ctx, id, status); err != nil {
		return err
	}
	if status == 1 {
		saved, err := models.FindTask(ctx, id)
		if err == nil {
			saved.Hosts = loadTaskHosts(ctx, saved)
			scheduler.Default.Add(saved)
		}
	} else {
		scheduler.Default.Remove(id)
	}
	return nil
}

func RunTask(ctx context.Context, id int) error {
	task, err := models.FindTask(ctx, id)
	if err != nil {
		return err
	}
	task.Hosts = loadTaskHosts(ctx, task)
	task.Spec = "手动运行"
	scheduler.Default.RunNow(context.WithoutCancel(ctx), task)
	return nil
}

func buildTask(form TaskForm) (models.Task, error) {
	name := strings.TrimSpace(form.Name)
	command := strings.TrimSpace(form.Command)
	if name == "" || command == "" {
		return models.Task{}, invalid("任务名称和命令不能为空")
	}
	if form.Level == 1 && strings.TrimSpace(form.Spec) == "" {
		return models.Task{}, invalid("请填写crontab表达式")
	}
	if form.Level == 1 {
		if _, err := cron.ParseStandard(form.Spec); err != nil {
			return models.Task{}, invalid("crontab表达式解析失败")
		}
	}
	if form.Protocol == 2 && form.ProjectID == 0 && strings.TrimSpace(form.HostID) == "" {
		return models.Task{}, invalid("请选择主机")
	}
	if form.Protocol == 1 {
		lower := strings.ToLower(command)
		if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
			return models.Task{}, invalid("请输入正确的URL地址")
		}
		if form.Timeout > 300 {
			return models.Task{}, invalid("HTTP任务超时时间不能超过300秒")
		}
	}
	if form.RetryTimes < 0 || form.RetryTimes > 10 {
		return models.Task{}, invalid("任务重试次数取值0-10")
	}
	if form.RetryInterval < 0 || form.RetryInterval > 3600 {
		return models.Task{}, invalid("任务重试间隔时间取值0-3600")
	}

	multi := int8(0)
	if form.Multi == 1 {
		multi = 1
	}
	notifyStatus := form.NotifyStatus
	if notifyStatus > 0 {
		notifyStatus--
	}
	notifyType := form.NotifyType
	if notifyType > 0 {
		notifyType--
	}
	dependencyTaskID := strings.TrimSpace(form.DependencyTaskID)
	spec := form.Spec
	if form.Level == 2 {
		dependencyTaskID = ""
		spec = ""
	}

	return models.Task{
		ID:               form.ID,
		Name:             name,
		Level:            form.Level,
		DependencyTaskID: dependencyTaskID,
		DependencyStatus: form.DependencyStatus,
		Spec:             spec,
		Protocol:         form.Protocol,
		Command:          command,
		HTTPMethod:       form.HTTPMethod,
		Timeout:          form.Timeout,
		Multi:            multi,
		RetryTimes:       form.RetryTimes,
		RetryInterval:    form.RetryInterval,
		NotifyStatus:     notifyStatus,
		NotifyType:       notifyType,
		NotifyReceiverID: form.NotifyReceiverID,
		NotifyKeyword:    form.NotifyKeyword,
		Tag:              form.Tag,
		Remark:           form.Remark,
		Status:           1,
		ProjectID:        form.ProjectID,
	}, nil
}

func loadTaskHosts(ctx context.Context, task models.Task) []models.Host {
	hosts, err := models.TaskHosts(ctx, task.ID)
	if err != nil {
		return []models.Host{}
	}
	if len(hosts) == 0 && task.ProjectID > 0 {
		projectHosts, err := models.ProjectHosts(ctx, task.ProjectID)
		if err == nil {
			hosts = projectHosts
		}
	}
	if hosts == nil {
		hosts = []models.Host{}
	}
	return hosts
}

func splitInts(value string) []int {
	out := make([]int, 0)
	for _, item := range strings.Split(value, ",") {
		id, err := strconv.Atoi(strings.TrimSpace(item))
		if err == nil && id > 0 {
			out = append(out, id)
		}
	}
	return out
}
