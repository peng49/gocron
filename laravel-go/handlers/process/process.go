package process

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/api"
	"app/models"
	"app/processmonitor"
	"app/rpc"
)

type processForm struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Command   string `json:"command"`
	Tag       string `json:"tag"`
	ProjectID int    `json:"project_id"`
	NumProc   int    `json:"num_proc"`
	LogFile   string `json:"log_file"`
	HostIDs   string `json:"host_ids"`
}

func Index(r *web.Request) *web.Response {
	_, pageSize, offset := api.Page(r)
	q := db.Table("process")
	if name := api.QueryString(r, "name"); name != "" {
		q = q.WhereRaw("name LIKE ?", "%"+name+"%")
	}
	if projectID := api.QueryInt(r, "project_id"); projectID > 0 {
		q = q.Where("project_id", "=", projectID)
	}
	if status := api.ClampStatusFilter(r); status >= 0 {
		q = q.Where("status", "=", status)
	}
	total, _ := q.Count(r)
	rows, err := q.OrderByDesc("id").Limit(pageSize).Offset(offset).Get[models.Process](r)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	for i := range rows {
		rows[i].Workers, _ = db.Table("process_worker").
			Where("process_id", "=", rows[i].ID).
			Where("is_valid", "=", 1).
			OrderBy("id").
			Get[models.ProcessWorker](r)
		rows[i].Hosts, _ = processHosts(r, rows[i].ID)
	}
	return api.Success("操作成功", map[string]any{"total": total, "data": rows})
}

func Get(r *web.Request) *web.Response {
	rows, err := db.Table("process").Where("id", "=", api.PathInt(r, "id")).Limit(1).Get[models.Process](r)
	if err != nil || len(rows) == 0 {
		return api.CommonFailure("进程不存在")
	}
	process := rows[0]
	process.Hosts, _ = processHosts(r, process.ID)
	process.Workers, _ = db.Table("process_worker").
		Where("process_id", "=", process.ID).
		Where("is_valid", "=", 1).
		OrderBy("id").
		Get[models.ProcessWorker](r)
	return api.Success("操作成功", process)
}

func Store(r *web.Request) *web.Response {
	var form processForm
	if err := r.BindInto(&form); err != nil {
		return api.CommonFailure("表单验证失败")
	}
	form.Name = strings.TrimSpace(form.Name)
	form.Command = strings.TrimSpace(form.Command)
	if form.Name == "" || form.Command == "" {
		return api.CommonFailure("进程名称和命令不能为空")
	}
	if form.NumProc <= 0 {
		form.NumProc = 1
	}
	now := time.Now()
	if form.ID == 0 {
		id, err := db.Table("process").InsertGetID(r, db.Values{
			"name":       form.Name,
			"command":    form.Command,
			"tag":        form.Tag,
			"project_id": form.ProjectID,
			"num_proc":   form.NumProc,
			"auto_start": 0,
			"enable":     1,
			"log_file":   form.LogFile,
			"created":    now,
		})
		if err != nil {
			return api.CommonFailure("保存失败")
		}
		form.ID = int(id)
	} else {
		_, err := db.Table("process").Where("id", "=", form.ID).Update(r, db.Values{
			"name":       form.Name,
			"command":    form.Command,
			"tag":        form.Tag,
			"project_id": form.ProjectID,
			"num_proc":   form.NumProc,
			"log_file":   form.LogFile,
		})
		if err != nil {
			return api.CommonFailure("保存失败")
		}
	}

	workers, _ := db.Table("process_worker").
		Where("process_id", "=", form.ID).
		Where("is_valid", "=", 1).
		OrderByDesc("id").
		Get[models.ProcessWorker](r)
	if len(workers) < form.NumProc {
		for i := len(workers); i < form.NumProc; i++ {
			_ = db.Table("process_worker").Insert(r, db.Values{
				"process_id":    form.ID,
				"host_id":       0,
				"pid":           0,
				"is_valid":      1,
				"state":         0,
				"created_at":    now,
				"start_at":      now,
				"last_check_at": now,
			})
		}
	} else if len(workers) > form.NumProc {
		hosts, _ := processHosts(r, form.ID)
		for _, worker := range workers[:len(workers)-form.NumProc] {
			for _, host := range hosts {
				if host.ID == worker.HostID && worker.Pid > 0 {
					_ = rpc.StopWorker(r, host.Name, host.Port, worker.Pid)
				}
			}
			_, _ = db.Table("process_worker").Where("id", "=", worker.ID).Update(r, db.Values{
				"is_valid": 0,
				"pid":      0,
				"state":    5,
			})
		}
	}

	_, _ = db.Table("process_host").Where("process_id", "=", form.ID).Delete(r)
	for _, hostID := range api.SplitInts(form.HostIDs) {
		_ = db.Table("process_host").Insert(r, db.Values{
			"process_id": form.ID,
			"host_id":    hostID,
		})
	}
	return api.Success("保存成功", nil)
}

func Start(r *web.Request) *web.Response {
	id := api.PathInt(r, "id")
	rows, _ := db.Table("process").Where("id", "=", id).Limit(1).Get[models.Process](r)
	if len(rows) == 0 {
		return api.CommonFailure("进程不存在")
	}
	if rows[0].Enable != 1 {
		return api.CommonFailure("进程不可用，请先启用进程")
	}
	_, err := db.Table("process").Where("id", "=", id).Update(r, db.Values{"status": 1})
	if err != nil {
		return api.CommonFailure("启动失败")
	}
	go processmonitor.Tick(context.WithoutCancel(r))
	return api.Success("操作成功", nil)
}

func Stop(r *web.Request) *web.Response {
	id := api.PathInt(r, "id")
	rows, _ := db.Table("process").Where("id", "=", id).Limit(1).Get[models.Process](r)
	if len(rows) == 0 {
		return api.CommonFailure("进程不存在")
	}
	_, _ = db.Table("process").Where("id", "=", id).Update(r, db.Values{"status": 2})
	if err := processmonitor.StopProcess(r, rows[0]); err != nil {
		return api.CommonFailure("停止失败")
	}
	return api.Success("操作成功", nil)
}

func Restart(r *web.Request) *web.Response {
	id := api.PathInt(r, "id")
	rows, _ := db.Table("process").Where("id", "=", id).Limit(1).Get[models.Process](r)
	if len(rows) == 0 {
		return api.CommonFailure("进程不存在")
	}
	_ = processmonitor.StopProcess(r, rows[0])
	_, _ = db.Table("process").Where("id", "=", id).Update(r, db.Values{"status": 1})
	go processmonitor.Tick(context.WithoutCancel(r))
	return api.Success("操作成功", nil)
}

func Enable(r *web.Request) *web.Response {
	_, err := db.Table("process").Where("id", "=", api.PathInt(r, "id")).Update(r, db.Values{"enable": 1})
	if err != nil {
		return api.CommonFailure("操作失败")
	}
	return api.Success("操作成功", nil)
}

func Disable(r *web.Request) *web.Response {
	id := api.PathInt(r, "id")
	if n, _ := db.Table("process_worker").
		Where("process_id", "=", id).
		Where("is_valid", "=", 1).
		Where("state", "=", 1).
		Count(r); n > 0 {
		return api.CommonFailure("进程存在运行中的工作进程,不能禁用,请先停止进程")
	}
	_, err := db.Table("process").Where("id", "=", id).Update(r, db.Values{"enable": 0})
	if err != nil {
		return api.CommonFailure("操作失败")
	}
	return api.Success("操作成功", nil)
}

func processHosts(ctx context.Context, processID int) ([]models.Host, error) {
	return db.Select[models.Host](ctx,
		"select h.* from host h inner join process_host ph on ph.host_id = h.id where ph.process_id = ? order by h.id", processID)
}
