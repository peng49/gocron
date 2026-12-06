package models

import "time"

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

func (Process) TableName() string { return "process" }

type ProcessHost struct {
	ID        int `json:"id" db:"id"`
	ProcessID int `json:"process_id" db:"process_id"`
	HostID    int `json:"host_id" db:"host_id"`
}

func (ProcessHost) TableName() string { return "process_host" }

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

func (ProcessWorker) TableName() string { return "process_worker" }
