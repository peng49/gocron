package models

import (
	"context"

	"go.laravel.com/db"
)

const HostTable = "host"

type Host struct {
	ID     int    `json:"id" db:"id"`
	Name   string `json:"name" db:"name"`
	Alias  string `json:"alias" db:"alias"`
	Port   int    `json:"port" db:"port"`
	Remark string `json:"remark" db:"remark"`
}

func (Host) TableName() string { return HostTable }

type HostFilter struct {
	Page     int
	PageSize int
	Name     string
	ID       int
}

func ListHosts(ctx context.Context, f HostFilter) ([]Host, int, error) {
	_, pageSize, offset := normalizePage(f.Page, f.PageSize)
	q := db.Table(HostTable)
	if f.Name != "" {
		q = q.WhereRaw("name LIKE ?", "%"+f.Name+"%")
	}
	if f.ID > 0 {
		q = q.Where("id", "=", f.ID)
	}
	total, err := q.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	hosts, err := q.OrderByDesc("id").Limit(pageSize).Offset(offset).Get[Host](ctx)
	if hosts == nil {
		hosts = []Host{}
	}
	return hosts, total, err
}

func AllHosts(ctx context.Context) ([]Host, error) {
	return db.Table(HostTable).OrderByDesc("id").Get[Host](ctx)
}

func FindHost(ctx context.Context, id int) (Host, error) {
	rows, err := db.Table(HostTable).Where("id", "=", id).Limit(1).Get[Host](ctx)
	if err != nil {
		return Host{}, err
	}
	if len(rows) == 0 {
		return Host{}, ErrNotFound
	}
	return rows[0], nil
}

func HostsByIDs(ctx context.Context, ids []int) ([]Host, error) {
	if len(ids) == 0 {
		return []Host{}, nil
	}
	return db.Table(HostTable).WhereIn("id", ids).OrderBy("id").Get[Host](ctx)
}

func HostNameExists(ctx context.Context, name string, excludeID int) (bool, error) {
	q := db.Table(HostTable).Where("name", "=", name)
	if excludeID > 0 {
		q = q.Where("id", "!=", excludeID)
	}
	n, err := q.Count(ctx)
	return n > 0, err
}

func CountHosts(ctx context.Context) (int, error) {
	return db.Table(HostTable).Count(ctx)
}

func InsertHost(ctx context.Context, host *Host) error {
	id, err := db.Table(HostTable).InsertGetID(ctx, db.Values{
		"name":   host.Name,
		"alias":  host.Alias,
		"port":   host.Port,
		"remark": host.Remark,
	})
	if err != nil {
		return err
	}
	host.ID = int(id)
	return nil
}

func UpdateHost(ctx context.Context, host *Host) error {
	_, err := db.Table(HostTable).Where("id", "=", host.ID).Update(ctx, db.Values{
		"name":   host.Name,
		"alias":  host.Alias,
		"port":   host.Port,
		"remark": host.Remark,
	})
	return err
}

func DeleteHost(ctx context.Context, id int) error {
	_, err := db.Table(HostTable).Where("id", "=", id).Delete(ctx)
	return err
}
