package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

const OperateLogTable = "operate_log"

type OperateLog struct {
	ID         int       `json:"id" db:"id"`
	Username   string    `json:"username" db:"username"`
	IP         string    `json:"ip" db:"ip"`
	URI        string    `json:"uri" db:"uri"`
	HTTPMethod string    `json:"http_method" db:"http_method"`
	Data       string    `json:"data" db:"data"`
	CreatedAt  time.Time `json:"created" db:"created"`
}

func (OperateLog) TableName() string { return OperateLogTable }

func CreateOperateLog(ctx context.Context, log *OperateLog) error {
	if log.CreatedAt.IsZero() {
		log.CreatedAt = time.Now()
	}
	return db.Table(OperateLogTable).Insert(ctx, db.Values{
		"username":    log.Username,
		"ip":          log.IP,
		"uri":         log.URI,
		"http_method": log.HTTPMethod,
		"data":        log.Data,
		"created":     log.CreatedAt,
	})
}

type ActiveUser struct {
	Username string `json:"username" db:"username"`
	Count    uint   `json:"count" db:"count"`
}

func ActiveUsers(ctx context.Context, limit int) ([]ActiveUser, error) {
	if limit <= 0 {
		limit = 12
	}
	rows, err := db.Select[ActiveUser](ctx,
		"select username, count(0) as count from operate_log where username != '' group by username order by count desc limit ?", limit)
	if rows == nil {
		rows = []ActiveUser{}
	}
	return rows, err
}
