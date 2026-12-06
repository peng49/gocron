package models

import "time"

type TaskHost struct {
	ID     int `json:"id" db:"id"`
	TaskID int `json:"task_id" db:"task_id"`
	HostID int `json:"host_id" db:"host_id"`
}

func (TaskHost) TableName() string { return "task_host" }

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

func (Task) TableName() string { return "task" }
