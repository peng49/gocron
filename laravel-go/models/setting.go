package models

type Setting struct {
	ID    int    `json:"id" db:"id"`
	Code  string `json:"code" db:"code"`
	Key   string `json:"key" db:"key"`
	Value string `json:"value" db:"value"`
}

func (Setting) TableName() string { return "setting" }
