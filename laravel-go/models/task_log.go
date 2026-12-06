package models

import "time"

type TaskLog struct {
	ID         int64      `json:"id" db:"id"`
	TaskID     int        `json:"task_id" db:"task_id"`
	Name       string     `json:"name" db:"name"`
	Spec       string     `json:"spec" db:"spec"`
	Protocol   int        `json:"protocol" db:"protocol"`
	Command    string     `json:"command" db:"command"`
	Timeout    int        `json:"timeout" db:"timeout"`
	RetryTimes int8       `json:"retry_times" db:"retry_times"`
	Hostname   string     `json:"hostname" db:"hostname"`
	StartTime  time.Time  `json:"start_time" db:"start_time"`
	EndTime    *time.Time `json:"end_time" db:"end_time"`
	Status     int8       `json:"status" db:"status"`
	Result     string     `json:"result" db:"result"`
	TotalTime  int        `json:"total_time" db:"-"`
}

func (TaskLog) TableName() string { return "task_log" }
