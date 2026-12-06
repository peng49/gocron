package project

import (
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/api"
	authsvc "app/auth"
	"app/models"
	"app/scheduler"
)

type projectForm struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Code    string `json:"code"`
	Remark  string `json:"remark"`
	HostIDs string `json:"host_ids"`
}

func Index(r *web.Request) *web.Response {
	_, pageSize, offset := api.Page(r)
	q := db.Table("project")
	if name := api.QueryString(r, "name"); name != "" {
		q = q.WhereRaw("name LIKE ?", "%"+name+"%")
	}
	total, _ := q.Count(r)
	projects, err := q.OrderByDesc("id").Limit(pageSize).Offset(offset).Get[models.Project](r)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	for i := range projects {
		projects[i].Hosts = projectHosts(r, projects[i].ID)
	}
	return api.Success("加载成功", map[string]any{"total": total, "projects": projects})
}

func All(r *web.Request) *web.Response {
	projects, err := db.Table("project").OrderByDesc("id").Get[models.Project](r)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("成功", map[string]any{"projects": projects})
}

func Store(r *web.Request) *web.Response {
	var form projectForm
	if err := r.BindInto(&form); err != nil {
		return api.CommonFailure("表单验证失败")
	}
	form.Name = strings.TrimSpace(form.Name)
	form.Code = strings.TrimSpace(form.Code)
	if form.Name == "" || form.Code == "" {
		return api.CommonFailure("名称和编码不能为空")
	}
	claims := authsvc.From(r.Context())
	now := time.Now()
	if form.ID == 0 {
		id, err := db.Table("project").InsertGetID(r, db.Values{
			"name":           form.Name,
			"code":           form.Code,
			"remark":         form.Remark,
			"created_at":     now,
			"create_user_id": claims.UID,
			"updated_at":     now,
			"update_user_id": claims.UID,
		})
		if err != nil {
			return api.CommonFailure("操作失败:" + err.Error())
		}
		form.ID = int(id)
	} else {
		_, err := db.Table("project").Where("id", "=", form.ID).Update(r, db.Values{
			"name":           form.Name,
			"code":           form.Code,
			"remark":         form.Remark,
			"updated_at":     now,
			"update_user_id": claims.UID,
		})
		if err != nil {
			return api.CommonFailure("操作失败:" + err.Error())
		}
	}

	_, _ = db.Table("project_host").Where("project_id", "=", form.ID).Delete(r)
	for _, hostID := range api.SplitInts(form.HostIDs) {
		_ = db.Table("project_host").Insert(r, db.Values{
			"project_id": form.ID,
			"host_id":    hostID,
		})
	}
	scheduler.ReloadProjectTasks(r, form.ID)
	return api.Success("操作成功", nil)
}

func projectHosts(r *web.Request, projectID int) []models.Host {
	hosts, _ := db.Select[models.Host](r,
		"select h.* from host h inner join project_host ph on ph.host_id = h.id where ph.project_id = ? order by h.id", projectID)
	return hosts
}
