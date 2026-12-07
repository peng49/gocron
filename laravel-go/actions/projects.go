package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"

	"app/models"
	"app/support/scheduler"
)

type ProjectForm struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Code    string `json:"code"`
	Remark  string `json:"remark"`
	HostIDs string `json:"host_ids"`
}

func ListProjects(ctx context.Context, filter models.ProjectFilter) ([]models.Project, int, error) {
	projects, total, err := models.ListProjects(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	ids := make([]int, 0, len(projects))
	for _, project := range projects {
		ids = append(ids, project.ID)
	}
	hostMap, err := models.ProjectHostsForProjects(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	for i := range projects {
		hosts := hostMap[projects[i].ID]
		if hosts == nil {
			hosts = []models.Host{}
		}
		projects[i].Hosts = hosts
	}
	return projects, total, nil
}

func AllProjects(ctx context.Context) ([]models.Project, error) {
	return models.AllProjects(ctx)
}

func SaveProject(ctx context.Context, form ProjectForm, userID int) error {
	name := strings.TrimSpace(form.Name)
	code := strings.TrimSpace(form.Code)
	if name == "" || code == "" {
		return invalid("名称和编码不能为空")
	}

	project := models.Project{
		ID:           form.ID,
		Name:         name,
		Code:         code,
		Remark:       form.Remark,
		CreateUserID: userID,
		UpdateUserID: userID,
	}
	hostIDs := splitInts(form.HostIDs)

	if err := db.Transaction(ctx, func(ctx context.Context) error {
		if project.ID == 0 {
			if err := models.InsertProject(ctx, &project); err != nil {
				return err
			}
		} else if err := models.UpdateProject(ctx, &project); err != nil {
			return err
		}
		return models.ReplaceProjectHosts(ctx, project.ID, hostIDs)
	}); err != nil {
		return err
	}

	scheduler.ReloadProjectTasks(ctx, project.ID)
	return nil
}
