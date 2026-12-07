package processmonitor

import (
	"context"
	"log/slog"
	"time"

	"app/models"
	"app/support/rpc"
)

// Tick checks every enabled, started process and keeps its workers running.
func Tick(ctx context.Context) {
	processes, err := models.ActiveProcesses(ctx)
	if err != nil {
		slog.Error("加载进程失败", "error", err)
		return
	}
	for _, process := range processes {
		checkProcess(ctx, process)
	}
}

func checkProcess(ctx context.Context, process models.Process) {
	workers, err := models.ValidWorkers(ctx, process.ID)
	if err != nil || len(workers) == 0 {
		return
	}
	hosts, err := models.ProcessHosts(ctx, process.ID)
	if err != nil || len(hosts) == 0 {
		hosts, err = models.ProjectHosts(ctx, process.ProjectID)
	}
	if err != nil || len(hosts) == 0 {
		return
	}

	index := 0
	for i := range workers {
		worker := &workers[i]
		if worker.HostID == 0 || worker.State == 5 {
			worker.HostID = hosts[index].ID
			index++
			if index == len(hosts) {
				index = 0
			}
		}
		host := findHost(hosts, worker.HostID)
		if host == nil {
			continue
		}
		if worker.Pid == 0 {
			startWorker(ctx, process, worker, host)
			worker.LastCheckAt = time.Now()
			saveWorker(ctx, worker)
			continue
		}
		state, err := rpc.WorkerState(ctx, host.Name, host.Port, worker.Pid)
		if err != nil {
			worker.State = 4
		} else if state != "running" {
			startWorker(ctx, process, worker, host)
		} else {
			worker.State = 1
		}
		worker.LastCheckAt = time.Now()
		saveWorker(ctx, worker)
	}
}

func saveWorker(ctx context.Context, worker *models.ProcessWorker) {
	if err := models.SaveWorker(ctx, worker); err != nil {
		slog.Error("更新进程 worker 失败", "worker_id", worker.ID, "error", err)
	}
}

func startWorker(ctx context.Context, process models.Process, worker *models.ProcessWorker, host *models.Host) {
	pid, err := rpc.StartWorker(ctx, host.Name, host.Port, process.Command, process.LogFile)
	worker.LastCheckAt = time.Now()
	if err != nil {
		worker.State = 4
		slog.Error("启动进程失败", "process_id", process.ID, "worker_id", worker.ID, "error", err)
		return
	}
	worker.Pid = int(pid)
	worker.State = 1
	worker.StartAt = time.Now()
}

func StopProcess(ctx context.Context, process models.Process) error {
	workers, err := models.ValidWorkers(ctx, process.ID)
	if err != nil {
		return err
	}
	hosts, _ := models.ProcessHosts(ctx, process.ID)
	for _, worker := range workers {
		host := findHost(hosts, worker.HostID)
		if host != nil && worker.Pid > 0 {
			_ = rpc.StopWorker(ctx, host.Name, host.Port, worker.Pid)
		}
		if err := models.StopWorkerRecord(ctx, worker.ID); err != nil {
			slog.Error("停止进程 worker 失败", "worker_id", worker.ID, "error", err)
		}
	}
	return nil
}

func findHost(hosts []models.Host, id int) *models.Host {
	for i := range hosts {
		if hosts[i].ID == id {
			return &hosts[i]
		}
	}
	return nil
}
