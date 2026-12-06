package task

import (
	"context"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/api"
	"app/models"
	"app/scheduler"
)

type taskForm struct {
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

func Index(r *web.Request) *web.Response {
	_, pageSize, offset := api.Page(r)
	q := db.Table("task")
	if name := api.QueryString(r, "name"); name != "" {
		q = q.WhereRaw("name LIKE ?", "%"+name+"%")
	}
	if projectID := api.QueryInt(r, "project_id"); projectID > 0 {
		q = q.Where("project_id", "=", projectID)
	}
	if protocol := api.QueryInt(r, "protocol"); protocol > 0 {
		q = q.Where("protocol", "=", protocol)
	}
	if tag := api.QueryString(r, "tag"); tag != "" {
		q = q.Where("tag", "=", tag)
	}
	if command := api.QueryString(r, "command"); command != "" {
		q = q.WhereRaw("command LIKE ?", "%"+command+"%")
	}
	if status := api.ClampStatusFilter(r); status >= 0 {
		q = q.Where("status", "=", status)
	}
	total, _ := q.Count(r)
	tasks, err := q.OrderByDesc("id").Limit(pageSize).Offset(offset).Get[models.Task](r)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	for i := range tasks {
		tasks[i].Hosts, _ = scheduler.LoadHosts(r, tasks[i])
		tasks[i].NextRunTime = scheduler.NextRunForSpec(tasks[i].Spec)
	}
	return api.Success("操作成功", map[string]any{"total": total, "data": tasks})
}

func Detail(r *web.Request) *web.Response {
	task, err := scheduler.LoadTask(r, api.PathInt(r, "id"))
	if err != nil || task.ID == 0 {
		return api.Success("操作成功", nil)
	}
	task.NextRunTime = scheduler.NextRunForSpec(task.Spec)
	return api.Success("操作成功", task)
}

func Store(r *web.Request) *web.Response {
	var form taskForm
	if err := r.BindInto(&form); err != nil {
		return api.CommonFailure("表单验证失败")
	}
	form.Name = strings.TrimSpace(form.Name)
	form.Command = strings.TrimSpace(form.Command)
	if form.Name == "" || form.Command == "" {
		return api.CommonFailure("任务名称和命令不能为空")
	}
	if form.Level == 1 && form.Spec == "" {
		return api.CommonFailure("请填写crontab表达式")
	}
	if form.Level == 1 {
		if _, err := cron.ParseStandard(form.Spec); err != nil {
			return api.CommonFailure("crontab表达式解析失败")
		}
	}
	if form.Protocol == 2 && form.ProjectID == 0 && strings.TrimSpace(form.HostID) == "" {
		return api.CommonFailure("请选择主机名")
	}
	if form.Protocol == 1 {
		lower := strings.ToLower(form.Command)
		if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
			return api.CommonFailure("请输入正确的URL地址")
		}
		if form.Timeout > 300 {
			return api.CommonFailure("HTTP任务超时时间不能超过300秒")
		}
	}
	if form.RetryTimes < 0 || form.RetryTimes > 10 {
		return api.CommonFailure("任务重试次数取值0-10")
	}
	if form.RetryInterval < 0 || form.RetryInterval > 3600 {
		return api.CommonFailure("任务重试间隔时间取值0-3600")
	}

	q := db.Table("task").Where("name", "=", form.Name).Where("status", "=", 1)
	if form.ID > 0 {
		q = q.Where("id", "!=", form.ID)
	}
	if n, _ := q.Count(r); n > 0 {
		return api.CommonFailure("任务名称已存在")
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

	now := time.Now()
	if form.ID == 0 {
		id, err := db.Table("task").InsertGetID(r, db.Values{
			"name":               form.Name,
			"level":              form.Level,
			"dependency_task_id": dependencyTaskID,
			"dependency_status":  form.DependencyStatus,
			"spec":               spec,
			"protocol":           form.Protocol,
			"command":            form.Command,
			"http_method":        form.HTTPMethod,
			"timeout":            form.Timeout,
			"multi":              multi,
			"retry_times":        form.RetryTimes,
			"retry_interval":     form.RetryInterval,
			"notify_status":      notifyStatus,
			"notify_type":        notifyType,
			"notify_receiver_id": form.NotifyReceiverID,
			"notify_keyword":     form.NotifyKeyword,
			"tag":                form.Tag,
			"remark":             form.Remark,
			"status":             1,
			"project_id":         form.ProjectID,
			"created":            now,
		})
		if err != nil {
			return api.CommonFailure("保存失败")
		}
		form.ID = int(id)
	} else {
		_, err := db.Table("task").Where("id", "=", form.ID).Update(r, db.Values{
			"name":               form.Name,
			"level":              form.Level,
			"dependency_task_id": dependencyTaskID,
			"dependency_status":  form.DependencyStatus,
			"spec":               spec,
			"protocol":           form.Protocol,
			"command":            form.Command,
			"http_method":        form.HTTPMethod,
			"timeout":            form.Timeout,
			"multi":              multi,
			"retry_times":        form.RetryTimes,
			"retry_interval":     form.RetryInterval,
			"notify_status":      notifyStatus,
			"notify_type":        notifyType,
			"notify_receiver_id": form.NotifyReceiverID,
			"notify_keyword":     form.NotifyKeyword,
			"tag":                form.Tag,
			"remark":             form.Remark,
			"project_id":         form.ProjectID,
		})
		if err != nil {
			return api.CommonFailure("保存失败")
		}
	}

	_, _ = db.Table("task_host").Where("task_id", "=", form.ID).Delete(r)
	if form.Protocol == 2 {
		for _, hostID := range api.SplitInts(form.HostID) {
			_ = db.Table("task_host").Insert(r, db.Values{
				"task_id": form.ID,
				"host_id": hostID,
			})
		}
	}

	task, _ := scheduler.LoadTask(r, form.ID)
	scheduler.Default.Add(task)
	return api.Success("保存成功", nil)
}

func Remove(r *web.Request) *web.Response {
	id := api.PathInt(r, "id")
	_, _ = db.Table("task_host").Where("task_id", "=", id).Delete(r)
	_, err := db.Table("task").Where("id", "=", id).Delete(r)
	if err != nil {
		return api.CommonFailure("操作失败")
	}
	scheduler.Default.Remove(id)
	return api.Success("操作成功", nil)
}

func Enable(r *web.Request) *web.Response  { return setStatus(r, 1) }
func Disable(r *web.Request) *web.Response { return setStatus(r, 0) }

func setStatus(r *web.Request, status int8) *web.Response {
	id := api.PathInt(r, "id")
	_, err := db.Table("task").Where("id", "=", id).Update(r, db.Values{"status": status})
	if err != nil {
		return api.CommonFailure("操作失败")
	}
	if status == 1 {
		task, _ := scheduler.LoadTask(r, id)
		scheduler.Default.Add(task)
	} else {
		scheduler.Default.Remove(id)
	}
	return api.Success("操作成功", nil)
}

func Run(r *web.Request) *web.Response {
	task, err := scheduler.LoadTask(r, api.PathInt(r, "id"))
	if err != nil || task.ID == 0 {
		return api.CommonFailure("获取任务详情失败")
	}
	task.Spec = "手动运行"
	scheduler.Default.RunNow(context.WithoutCancel(r), task)
	return api.Success("任务已开始运行, 请到任务日志中查看结果", nil)
}
