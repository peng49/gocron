package models

type Host struct {
	ID     int    `json:"id" db:"id"`
	Name   string `json:"name" db:"name"`
	Alias  string `json:"alias" db:"alias"`
	Port   int    `json:"port" db:"port"`
	Remark string `json:"remark" db:"remark"`
}

func (Host) TableName() string { return "host" }
