package models

import "time"

type Project struct {
	ID           int       `json:"id" db:"id"`
	Name         string    `json:"name" db:"name"`
	Code         string    `json:"code" db:"code"`
	Remark       string    `json:"remark" db:"remark"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	CreateUserID int       `json:"create_user_id" db:"create_user_id"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
	UpdateUserID int       `json:"update_user_id" db:"update_user_id"`
	Hosts        []Host    `json:"hosts" db:"-"`
}

func (Project) TableName() string { return "project" }

type ProjectHost struct {
	ID        int `json:"id" db:"id"`
	ProjectID int `json:"project_id" db:"project_id"`
	HostID    int `json:"host_id" db:"host_id"`
}

func (ProjectHost) TableName() string { return "project_host" }
