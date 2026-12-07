package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

const UserTable = "user"

type User struct {
	ID        int       `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Password  string    `json:"-" db:"password"`
	Salt      string    `json:"-" db:"salt"`
	Email     string    `json:"email" db:"email"`
	Source    string    `json:"source" db:"source"`
	CreatedAt time.Time `json:"created" db:"created"`
	UpdatedAt time.Time `json:"updated" db:"updated"`
	IsAdmin   int8      `json:"is_admin" db:"is_admin"`
	Status    int8      `json:"status" db:"status"`
}

func (User) TableName() string { return UserTable }

type UserFilter struct {
	Page     int
	PageSize int
}

func ListUsers(ctx context.Context, f UserFilter) ([]User, int, error) {
	_, pageSize, offset := normalizePage(f.Page, f.PageSize)
	total, err := db.Table(UserTable).Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	users, err := db.Table(UserTable).OrderByDesc("id").Limit(pageSize).Offset(offset).Get[User](ctx)
	if users == nil {
		users = []User{}
	}
	return users, total, err
}

func FindUser(ctx context.Context, id int) (User, error) {
	rows, err := db.Table(UserTable).Where("id", "=", id).Limit(1).Get[User](ctx)
	if err != nil {
		return User{}, err
	}
	if len(rows) == 0 {
		return User{}, ErrNotFound
	}
	return rows[0], nil
}

func FindLoginUser(ctx context.Context, account string) (User, error) {
	rows, err := db.Table(UserTable).
		WhereRaw("(name = ? OR email = ?)", account, account).
		Where("status", "=", 1).
		Limit(1).
		Get[User](ctx)
	if err != nil {
		return User{}, err
	}
	if len(rows) == 0 {
		return User{}, ErrNotFound
	}
	return rows[0], nil
}

func UserNameExists(ctx context.Context, name string, excludeID int) (bool, error) {
	q := db.Table(UserTable).Where("name", "=", name)
	if excludeID > 0 {
		q = q.Where("id", "!=", excludeID)
	}
	n, err := q.Count(ctx)
	return n > 0, err
}

func UserEmailExists(ctx context.Context, email string, excludeID int) (bool, error) {
	q := db.Table(UserTable).Where("email", "=", email)
	if excludeID > 0 {
		q = q.Where("id", "!=", excludeID)
	}
	n, err := q.Count(ctx)
	return n > 0, err
}

func CountUsers(ctx context.Context) (int, error) {
	return db.Table(UserTable).Count(ctx)
}

func InsertUser(ctx context.Context, user *User) error {
	now := time.Now()
	if user.Source == "" {
		user.Source = "system"
	}
	user.CreatedAt = now
	user.UpdatedAt = now
	id, err := db.Table(UserTable).InsertGetID(ctx, db.Values{
		"name":     user.Name,
		"password": user.Password,
		"salt":     user.Salt,
		"email":    user.Email,
		"source":   user.Source,
		"created":  now,
		"updated":  now,
		"is_admin": user.IsAdmin,
		"status":   user.Status,
	})
	if err != nil {
		return err
	}
	user.ID = int(id)
	return nil
}

func UpdateUser(ctx context.Context, user *User) error {
	now := time.Now()
	user.UpdatedAt = now
	_, err := db.Table(UserTable).Where("id", "=", user.ID).Update(ctx, db.Values{
		"name":     user.Name,
		"email":    user.Email,
		"status":   user.Status,
		"is_admin": user.IsAdmin,
		"updated":  now,
	})
	return err
}

func DeleteUser(ctx context.Context, id int) error {
	_, err := db.Table(UserTable).Where("id", "=", id).Delete(ctx)
	return err
}

func SetUserStatus(ctx context.Context, id int, status int8) error {
	_, err := db.Table(UserTable).Where("id", "=", id).Update(ctx, db.Values{
		"status":  status,
		"updated": time.Now(),
	})
	return err
}

func SetUserPassword(ctx context.Context, id int, hash, salt string) error {
	_, err := db.Table(UserTable).Where("id", "=", id).Update(ctx, db.Values{
		"password": hash,
		"salt":     salt,
		"updated":  time.Now(),
	})
	return err
}
