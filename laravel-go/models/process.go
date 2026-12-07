package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

const (
	ProcessTable       = "process"
	ProcessHostTable   = "process_host"
	ProcessWorkerTable = "process_worker"
)

type Process struct {
	ID          int             `json:"id" db:"id"`
	Name        string          `json:"name" db:"name"`
	Command     string          `json:"command" db:"command"`
	Status      int8            `json:"status" db:"status"`
	Tag         string          `json:"tag" db:"tag"`
	ProjectID   int             `json:"project_id" db:"project_id"`
	NumProc     int             `json:"num_proc" db:"num_proc"`
	AutoStart   int8            `json:"auto_start" db:"auto_start"`
	AuthRestart int8            `json:"auth_restart" db:"auth_restart"`
	Enable      int8            `json:"enable" db:"enable"`
	LogFile     string          `json:"log_file" db:"log_file"`
	CreatedAt   time.Time       `json:"created" db:"created"`
	Workers     []ProcessWorker `json:"workers" db:"-"`
	Hosts       []Host          `json:"hosts" db:"-"`
}

func (Process) TableName() string { return ProcessTable }

type ProcessHost struct {
	ID        int `json:"id" db:"id"`
	ProcessID int `json:"process_id" db:"process_id"`
	HostID    int `json:"host_id" db:"host_id"`
}

func (ProcessHost) TableName() string { return ProcessHostTable }

type ProcessWorker struct {
	ID          int64     `json:"id" db:"id"`
	HostID      int       `json:"host_id" db:"host_id"`
	ProcessID   int       `json:"process_id" db:"process_id"`
	Pid         int       `json:"pid" db:"pid"`
	IsValid     int8      `json:"is_valid" db:"is_valid"`
	State       int8      `json:"state" db:"state"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	StartAt     time.Time `json:"start_at" db:"start_at"`
	LastCheckAt time.Time `json:"last_check_at" db:"last_check_at"`
}

func (ProcessWorker) TableName() string { return ProcessWorkerTable }

type ProcessFilter struct {
	Page      int
	PageSize  int
	Name      string
	ProjectID int
	Status    *int8
}

func ListProcesses(ctx context.Context, f ProcessFilter) ([]Process, int, error) {
	_, pageSize, offset := normalizePage(f.Page, f.PageSize)
	q := db.Table(ProcessTable)
	if f.Name != "" {
		q = q.WhereRaw("name LIKE ?", "%"+f.Name+"%")
	}
	if f.ProjectID > 0 {
		q = q.Where("project_id", "=", f.ProjectID)
	}
	if f.Status != nil {
		q = q.Where("status", "=", *f.Status)
	}
	total, err := q.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.OrderByDesc("id").Limit(pageSize).Offset(offset).Get[Process](ctx)
	if rows == nil {
		rows = []Process{}
	}
	return rows, total, err
}

func AllProcesses(ctx context.Context) ([]Process, error) {
	return db.Table(ProcessTable).OrderByDesc("id").Get[Process](ctx)
}

func FindProcess(ctx context.Context, id int) (Process, error) {
	rows, err := db.Table(ProcessTable).Where("id", "=", id).Limit(1).Get[Process](ctx)
	if err != nil {
		return Process{}, err
	}
	if len(rows) == 0 {
		return Process{}, ErrNotFound
	}
	return rows[0], nil
}

func ActiveProcesses(ctx context.Context) ([]Process, error) {
	return db.Table(ProcessTable).
		Where("status", "=", 1).
		Where("enable", "=", 1).
		Get[Process](ctx)
}

func CountProcesses(ctx context.Context) (int, error) {
	return db.Table(ProcessTable).Count(ctx)
}

func ProcessesCreatedSince(ctx context.Context, since time.Time) ([]CreatedRow, error) {
	rows, err := db.Table(ProcessTable).
		Select("project_id", "created").
		Where("created", ">", since).
		Get[CreatedRow](ctx)
	if rows == nil {
		rows = []CreatedRow{}
	}
	return rows, err
}

func InsertProcess(ctx context.Context, process *Process) error {
	if process.NumProc <= 0 {
		process.NumProc = 1
	}
	if process.Enable == 0 {
		process.Enable = 1
	}
	process.CreatedAt = time.Now()
	id, err := db.Table(ProcessTable).InsertGetID(ctx, db.Values{
		"name":         process.Name,
		"command":      process.Command,
		"tag":          process.Tag,
		"project_id":   process.ProjectID,
		"num_proc":     process.NumProc,
		"auto_start":   process.AutoStart,
		"auth_restart": process.AuthRestart,
		"enable":       process.Enable,
		"log_file":     process.LogFile,
		"created":      process.CreatedAt,
	})
	if err != nil {
		return err
	}
	process.ID = int(id)
	return nil
}

func UpdateProcess(ctx context.Context, process *Process) error {
	_, err := db.Table(ProcessTable).Where("id", "=", process.ID).Update(ctx, db.Values{
		"name":       process.Name,
		"command":    process.Command,
		"tag":        process.Tag,
		"project_id": process.ProjectID,
		"num_proc":   process.NumProc,
		"log_file":   process.LogFile,
	})
	return err
}

func SetProcessStatus(ctx context.Context, id int, status int8) error {
	_, err := db.Table(ProcessTable).Where("id", "=", id).Update(ctx, db.Values{"status": status})
	return err
}

func SetProcessEnable(ctx context.Context, id int, enable int8) error {
	_, err := db.Table(ProcessTable).Where("id", "=", id).Update(ctx, db.Values{"enable": enable})
	return err
}

func ReplaceProcessHosts(ctx context.Context, processID int, hostIDs []int) error {
	if _, err := db.Table(ProcessHostTable).Where("process_id", "=", processID).Delete(ctx); err != nil {
		return err
	}
	if len(hostIDs) == 0 {
		return nil
	}
	rows := make([]db.Values, 0, len(hostIDs))
	for _, hostID := range hostIDs {
		rows = append(rows, db.Values{
			"process_id": processID,
			"host_id":    hostID,
		})
	}
	return db.Table(ProcessHostTable).Insert(ctx, rows...)
}

func ProcessHosts(ctx context.Context, processID int) ([]Host, error) {
	rows, err := db.Select[Host](ctx,
		"select h.* from host h inner join process_host ph on ph.host_id = h.id where ph.process_id = ? order by h.id", processID)
	if rows == nil {
		rows = []Host{}
	}
	return rows, err
}

func ProcessHostsForProcesses(ctx context.Context, processIDs []int) (map[int][]Host, error) {
	out := make(map[int][]Host, len(processIDs))
	if len(processIDs) == 0 {
		return out, nil
	}
	rows, err := db.Table(ProcessHostTable).WhereIn("process_id", processIDs).Get[ProcessHost](ctx)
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
			out[row.ProcessID] = append(out[row.ProcessID], host)
		}
	}
	return out, nil
}

func ValidWorkers(ctx context.Context, processID int) ([]ProcessWorker, error) {
	rows, err := db.Table(ProcessWorkerTable).
		Where("process_id", "=", processID).
		Where("is_valid", "=", 1).
		OrderBy("id").
		Get[ProcessWorker](ctx)
	if rows == nil {
		rows = []ProcessWorker{}
	}
	return rows, err
}

func ValidWorkersForProcesses(ctx context.Context, processIDs []int) (map[int][]ProcessWorker, error) {
	out := make(map[int][]ProcessWorker, len(processIDs))
	if len(processIDs) == 0 {
		return out, nil
	}
	rows, err := db.Table(ProcessWorkerTable).
		WhereIn("process_id", processIDs).
		Where("is_valid", "=", 1).
		OrderBy("id").
		Get[ProcessWorker](ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.ProcessID] = append(out[row.ProcessID], row)
	}
	return out, nil
}

func CreateWorker(ctx context.Context, worker *ProcessWorker) error {
	now := time.Now()
	if worker.CreatedAt.IsZero() {
		worker.CreatedAt = now
	}
	if worker.StartAt.IsZero() {
		worker.StartAt = now
	}
	if worker.LastCheckAt.IsZero() {
		worker.LastCheckAt = now
	}
	id, err := db.Table(ProcessWorkerTable).InsertGetID(ctx, db.Values{
		"process_id":    worker.ProcessID,
		"host_id":       worker.HostID,
		"pid":           worker.Pid,
		"is_valid":      worker.IsValid,
		"state":         worker.State,
		"created_at":    worker.CreatedAt,
		"start_at":      worker.StartAt,
		"last_check_at": worker.LastCheckAt,
	})
	if err != nil {
		return err
	}
	worker.ID = id
	return nil
}

func SaveWorker(ctx context.Context, worker *ProcessWorker) error {
	_, err := db.Table(ProcessWorkerTable).Where("id", "=", worker.ID).Update(ctx, db.Values{
		"host_id":       worker.HostID,
		"pid":           worker.Pid,
		"state":         worker.State,
		"start_at":      worker.StartAt,
		"last_check_at": worker.LastCheckAt,
	})
	return err
}

func StopWorkerRecord(ctx context.Context, workerID int64) error {
	_, err := db.Table(ProcessWorkerTable).Where("id", "=", workerID).Update(ctx, db.Values{
		"pid":   0,
		"state": 5,
	})
	return err
}

func InvalidateWorker(ctx context.Context, workerID int64) error {
	_, err := db.Table(ProcessWorkerTable).Where("id", "=", workerID).Update(ctx, db.Values{
		"is_valid": 0,
		"pid":      0,
		"state":    5,
	})
	return err
}

func CountRunningWorkers(ctx context.Context, processID int) (int, error) {
	return db.Table(ProcessWorkerTable).
		Where("process_id", "=", processID).
		Where("is_valid", "=", 1).
		Where("state", "=", 1).
		Count(ctx)
}
