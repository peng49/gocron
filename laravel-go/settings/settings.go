package settings

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

// Rows returns every setting row with the given code.
func Rows(ctx context.Context, code string) ([]models.Setting, error) {
	return db.Table("setting").Where("code", "=", code).Get[models.Setting](ctx)
}

// System returns the key/value pairs stored under code = "system".
func System(ctx context.Context) (map[string]string, error) {
	rows, err := Rows(ctx, "system")
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(rows))
	for _, row := range rows {
		out[row.Key] = row.Value
	}
	return out, nil
}

// Set upserts one setting row.
func Set(ctx context.Context, code, key, value string) error {
	rows, err := db.Table("setting").
		Where("code", "=", code).
		Where("key", "=", key).
		Limit(1).
		Get[models.Setting](ctx)
	if err != nil {
		return err
	}
	if len(rows) > 0 {
		_, err = db.Table("setting").Where("id", "=", rows[0].ID).Update(ctx, db.Values{"value": value})
		return err
	}
	return db.Table("setting").Insert(ctx, db.Values{
		"code":  code,
		"key":   key,
		"value": value,
	})
}

// Get returns one setting value, or "".
func Get(ctx context.Context, code, key string) string {
	rows, _ := db.Table("setting").
		Where("code", "=", code).
		Where("key", "=", key).
		Limit(1).
		Get[models.Setting](ctx)
	if len(rows) == 0 {
		return ""
	}
	return rows[0].Value
}
