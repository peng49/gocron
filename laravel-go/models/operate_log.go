package models

import "time"

type OperateLog struct {
	ID         int       `json:"id" db:"id"`
	Username   string    `json:"username" db:"username"`
	IP         string    `json:"ip" db:"ip"`
	URI        string    `json:"uri" db:"uri"`
	HTTPMethod string    `json:"http_method" db:"http_method"`
	Data       string    `json:"data" db:"data"`
	CreatedAt  time.Time `json:"created" db:"created"`
}

func (OperateLog) TableName() string { return "operate_log" }
