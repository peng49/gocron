package models

import "time"

type LoginLog struct {
	ID        int       `json:"id" db:"id"`
	Username  string    `json:"username" db:"username"`
	IP        string    `json:"ip" db:"ip"`
	CreatedAt time.Time `json:"created" db:"created"`
}

func (LoginLog) TableName() string { return "login_log" }
