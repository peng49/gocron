package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"

	"app/models"
	"app/support/processmonitor"
	"app/support/rpc"
)

type ProcessForm struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Command   string `json:"command"`
	Tag       string `json:"tag"`
	ProjectID int    `json:"project_id"`
	NumProc   int    `json:"num_proc"`
	LogFile   string `json:"log_file"`
	HostIDs   string `json:"host_ids"`
}

type stopRequest struct {
	host models.Host
	pid  int
}

func ListProcesses(ctx context.Context, filter models.ProcessFilter) ([]models.Process, int, error) {
	rows, total, err := models.ListProcesses(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	ids := make([]int, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	workerMap, err := models.ValidWorkersForProcesses(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	hostMap, err := models.ProcessHostsForProcesses(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	for i := range rows {
		workers := workerMap[rows[i].ID]
		if workers == nil {
			workers = []models.ProcessWorker{}
		}
		hosts := hostMap[rows[i].ID]
		if hosts == nil {
			hosts = []models.Host{}
		}
		rows[i].Workers = workers
		rows[i].Hosts = hosts
	}
	return rows, total, nil
}

func GetProcess(ctx context.Context, id int) (models.Process, error) {
	process, err := models.FindProcess(ctx, id)
	if err != nil {
		return models.Process{}, err
	}
	process.Hosts, _ = models.ProcessHosts(ctx, process.ID)
	process.Workers, _ = models.ValidWorkers(ctx, process.ID)
	if process.Hosts == nil {
		process.Hosts = []models.Host{}
	}
	if process.Workers == nil {
		process.Workers = []models.ProcessWorker{}
	}
	return process, nil
}

func SaveProcess(ctx context.Context, form ProcessForm) error {
	name := strings.TrimSpace(form.Name)
	command := strings.TrimSpace(form.Command)
	if name == "" || command == "" {
		return invalid("进程名称和命令不能为空")
	}
	if form.NumProc <= 0 {
		form.NumProc = 1
	}

	process := models.Process{
		ID:        form.ID,
		Name:      name,
		Command:   command,
		Tag:       form.Tag,
		ProjectID: form.ProjectID,
		NumProc:   form.NumProc,
		LogFile:   form.LogFile,
	}
	hostIDs := splitInts(form.HostIDs)

	oldHosts := []models.Host{}
	if form.ID > 0 {
		oldHosts, _ = models.ProcessHosts(ctx, form.ID)
	}

	var stops []stopRequest
	if err := db.Transaction(ctx, func(ctx context.Context) error {
		stops = stops[:0]
		if process.ID == 0 {
			if err := models.InsertProcess(ctx, &process); err != nil {
				return err
			}
		} else if err := models.UpdateProcess(ctx, &process); err != nil {
			return err
		}

		workers, err := models.ValidWorkers(ctx, process.ID)
		if err != nil {
			return err
		}
		switch {
		case len(workers) < process.NumProc:
			for i := len(workers); i < process.NumProc; i++ {
				worker := models.ProcessWorker{
					ProcessID: process.ID,
					IsValid:   1,
					State:     0,
				}
				if err := models.CreateWorker(ctx, &worker); err != nil {
					return err
				}
			}
		case len(workers) > process.NumProc:
			for _, worker := range workers[process.NumProc:] {
				if worker.Pid > 0 {
					if host := findProcessHost(oldHosts, worker.HostID); host != nil {
						stops = append(stops, stopRequest{host: *host, pid: worker.Pid})
					}
				}
				if err := models.InvalidateWorker(ctx, worker.ID); err != nil {
					return err
				}
			}
		}

		return models.ReplaceProcessHosts(ctx, process.ID, hostIDs)
	}); err != nil {
		return err
	}

	for _, stop := range stops {
		_ = rpc.StopWorker(ctx, stop.host.Name, stop.host.Port, stop.pid)
	}
	return nil
}

func StartProcess(ctx context.Context, id int) error {
	process, err := models.FindProcess(ctx, id)
	if err != nil {
		return invalid("进程不存在")
	}
	if process.Enable != 1 {
		return invalid("进程不可用，请先启用进程")
	}
	if err := models.SetProcessStatus(ctx, id, 1); err != nil {
		return err
	}
	go processmonitor.Tick(context.WithoutCancel(ctx))
	return nil
}

func StopProcess(ctx context.Context, id int) error {
	process, err := models.FindProcess(ctx, id)
	if err != nil {
		return invalid("进程不存在")
	}
	if err := models.SetProcessStatus(ctx, id, 2); err != nil {
		return err
	}
	if err := processmonitor.StopProcess(ctx, process); err != nil {
		return invalid("停止失败")
	}
	return nil
}

func RestartProcess(ctx context.Context, id int) error {
	process, err := models.FindProcess(ctx, id)
	if err != nil {
		return invalid("进程不存在")
	}
	_ = processmonitor.StopProcess(ctx, process)
	if err := models.SetProcessStatus(ctx, id, 1); err != nil {
		return err
	}
	go processmonitor.Tick(context.WithoutCancel(ctx))
	return nil
}

func EnableProcess(ctx context.Context, id int) error {
	return models.SetProcessEnable(ctx, id, 1)
}

func DisableProcess(ctx context.Context, id int) error {
	count, err := models.CountRunningWorkers(ctx, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return invalid("进程存在运行中的工作进程,不能禁用,请先停止进程")
	}
	return models.SetProcessEnable(ctx, id, 0)
}

func findProcessHost(hosts []models.Host, id int) *models.Host {
	for i := range hosts {
		if hosts[i].ID == id {
			return &hosts[i]
		}
	}
	return nil
}
