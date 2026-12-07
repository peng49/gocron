package models

import (
	"context"

	"go.laravel.com/db"
)

const SettingTable = "setting"

type Setting struct {
	ID    int    `json:"id" db:"id"`
	Code  string `json:"code" db:"code"`
	Key   string `json:"key" db:"key"`
	Value string `json:"value" db:"value"`
}

func (Setting) TableName() string { return SettingTable }

func SettingRows(ctx context.Context, code string) ([]Setting, error) {
	rows, err := db.Table(SettingTable).Where("code", "=", code).Get[Setting](ctx)
	if rows == nil {
		rows = []Setting{}
	}
	return rows, err
}

func SystemSettings(ctx context.Context) (map[string]string, error) {
	rows, err := SettingRows(ctx, "system")
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(rows))
	for _, row := range rows {
		out[row.Key] = row.Value
	}
	return out, nil
}

func SetSetting(ctx context.Context, code, key, value string) error {
	return db.Table(SettingTable).UpdateOrInsert(ctx,
		db.Values{"code": code, "key": key},
		db.Values{"value": value},
	)
}

func SetSettings(ctx context.Context, code string, values map[string]string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		for key, value := range values {
			if err := SetSetting(ctx, code, key, value); err != nil {
				return err
			}
		}
		return nil
	})
}

func GetSetting(ctx context.Context, code, key string) string {
	rows, err := db.Table(SettingTable).
		Where("code", "=", code).
		Where("key", "=", key).
		Limit(1).
		Get[Setting](ctx)
	if err != nil || len(rows) == 0 {
		return ""
	}
	return rows[0].Value
}
