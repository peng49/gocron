package models

import "time"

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

func (User) TableName() string { return "user" }
