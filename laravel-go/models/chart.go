package models

type ChartNew struct {
	ProjectID   int    `json:"project_id" db:"project_id"`
	ProjectName string `json:"project_name" db:"project_name"`
	Week        string `json:"week" db:"week"`
	Count       int    `json:"count" db:"count"`
}
