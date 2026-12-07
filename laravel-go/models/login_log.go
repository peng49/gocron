package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

const LoginLogTable = "login_log"

type LoginLog struct {
	ID        int       `json:"id" db:"id"`
	Username  string    `json:"username" db:"username"`
	IP        string    `json:"ip" db:"ip"`
	CreatedAt time.Time `json:"created" db:"created"`
}

func (LoginLog) TableName() string { return LoginLogTable }

func CreateLoginLog(ctx context.Context, username, ip string) error {
	return db.Table(LoginLogTable).Insert(ctx, db.Values{
		"username": username,
		"ip":       ip,
		"created":  time.Now(),
	})
}

func ListLoginLogs(ctx context.Context, page, pageSize int) ([]LoginLog, int, error) {
	_, pageSize, offset := normalizePage(page, pageSize)
	total, err := db.Table(LoginLogTable).Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	logs, err := db.Table(LoginLogTable).OrderByDesc("id").Limit(pageSize).Offset(offset).Get[LoginLog](ctx)
	if logs == nil {
		logs = []LoginLog{}
	}
	return logs, total, err
}
