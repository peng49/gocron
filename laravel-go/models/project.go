package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

const (
	ProjectTable     = "project"
	ProjectHostTable = "project_host"
)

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

func (Project) TableName() string { return ProjectTable }

type ProjectHost struct {
	ID        int `json:"id" db:"id"`
	ProjectID int `json:"project_id" db:"project_id"`
	HostID    int `json:"host_id" db:"host_id"`
}

func (ProjectHost) TableName() string { return ProjectHostTable }

type ProjectFilter struct {
	Page     int
	PageSize int
	Name     string
}

type ProjectTaskChart struct {
	Name  string `json:"name" db:"name"`
	Value int64  `json:"value" db:"value"`
}

func ListProjects(ctx context.Context, f ProjectFilter) ([]Project, int, error) {
	_, pageSize, offset := normalizePage(f.Page, f.PageSize)
	q := db.Table(ProjectTable)
	if f.Name != "" {
		q = q.WhereRaw("name LIKE ?", "%"+f.Name+"%")
	}
	total, err := q.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	projects, err := q.OrderByDesc("id").Limit(pageSize).Offset(offset).Get[Project](ctx)
	if projects == nil {
		projects = []Project{}
	}
	return projects, total, err
}

func AllProjects(ctx context.Context) ([]Project, error) {
	return db.Table(ProjectTable).OrderByDesc("id").Get[Project](ctx)
}

func FindProject(ctx context.Context, id int) (Project, error) {
	rows, err := db.Table(ProjectTable).Where("id", "=", id).Limit(1).Get[Project](ctx)
	if err != nil {
		return Project{}, err
	}
	if len(rows) == 0 {
		return Project{}, ErrNotFound
	}
	return rows[0], nil
}

func InsertProject(ctx context.Context, project *Project) error {
	now := time.Now()
	project.CreatedAt = now
	project.UpdatedAt = now
	id, err := db.Table(ProjectTable).InsertGetID(ctx, db.Values{
		"name":           project.Name,
		"code":           project.Code,
		"remark":         project.Remark,
		"created_at":     now,
		"create_user_id": project.CreateUserID,
		"updated_at":     now,
		"update_user_id": project.UpdateUserID,
	})
	if err != nil {
		return err
	}
	project.ID = int(id)
	return nil
}

func UpdateProject(ctx context.Context, project *Project) error {
	now := time.Now()
	project.UpdatedAt = now
	_, err := db.Table(ProjectTable).Where("id", "=", project.ID).Update(ctx, db.Values{
		"name":           project.Name,
		"code":           project.Code,
		"remark":         project.Remark,
		"updated_at":     now,
		"update_user_id": project.UpdateUserID,
	})
	return err
}

func ReplaceProjectHosts(ctx context.Context, projectID int, hostIDs []int) error {
	if _, err := db.Table(ProjectHostTable).Where("project_id", "=", projectID).Delete(ctx); err != nil {
		return err
	}
	if len(hostIDs) == 0 {
		return nil
	}
	rows := make([]db.Values, 0, len(hostIDs))
	for _, hostID := range hostIDs {
		rows = append(rows, db.Values{
			"project_id": projectID,
			"host_id":    hostID,
		})
	}
	return db.Table(ProjectHostTable).Insert(ctx, rows...)
}

func ProjectHosts(ctx context.Context, projectID int) ([]Host, error) {
	rows, err := db.Table(ProjectHostTable).Where("project_id", "=", projectID).Get[ProjectHost](ctx)
	if err != nil || len(rows) == 0 {
		return []Host{}, err
	}
	ids := make([]int, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.HostID)
	}
	return HostsByIDs(ctx, ids)
}

func ProjectHostsForProjects(ctx context.Context, projectIDs []int) (map[int][]Host, error) {
	out := make(map[int][]Host, len(projectIDs))
	if len(projectIDs) == 0 {
		return out, nil
	}
	rows, err := db.Table(ProjectHostTable).WhereIn("project_id", projectIDs).Get[ProjectHost](ctx)
	if err != nil {
		return nil, err
	}
	hostIDs := make([]int, 0, len(rows))
	for _, row := range rows {
		hostIDs = append(hostIDs, row.HostID)
	}
	hosts, err := HostsByIDs(ctx, hostIDs)
	if err != nil {
		return nil, err
	}
	hostMap := make(map[int]Host, len(hosts))
	for _, host := range hosts {
		hostMap[host.ID] = host
	}
	for _, row := range rows {
		if host, ok := hostMap[row.HostID]; ok {
			out[row.ProjectID] = append(out[row.ProjectID], host)
		}
	}
	return out, nil
}

func CountProjects(ctx context.Context) (int, error) {
	return db.Table(ProjectTable).Count(ctx)
}

func ProjectsCreatedSince(ctx context.Context, since time.Time) ([]CreatedRow, error) {
	rows, err := db.Select[CreatedRow](ctx,
		"select id as project_id, created_at as created from project where created_at > ?", since)
	if rows == nil {
		rows = []CreatedRow{}
	}
	return rows, err
}

func ProjectNameMap(ctx context.Context) (map[int]string, error) {
	projects, err := db.Select[Project](ctx, "select id, name from project")
	if err != nil {
		return nil, err
	}
	out := map[int]string{0: "项目待定"}
	for _, project := range projects {
		out[project.ID] = project.Name
	}
	return out, nil
}

func ProjectTaskCounts(ctx context.Context) ([]ProjectTaskChart, error) {
	rows, err := db.Select[ProjectTaskChart](ctx,
		"select p.name, count(t.id) as value from project p left join task t on t.project_id = p.id group by p.id")
	if err != nil {
		return nil, err
	}
	if rows == nil {
		return []ProjectTaskChart{}, nil
	}
	return rows, nil
}
