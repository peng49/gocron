package host

import (
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/api"
	"app/models"
	"app/rpc"
	"app/scheduler"
)

type hostForm struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Alias  string `json:"alias"`
	Port   int    `json:"port"`
	Remark string `json:"remark"`
}

func Index(r *web.Request) *web.Response {
	_, pageSize, offset := api.Page(r)
	q := db.Table("host")
	if name := api.QueryString(r, "name"); name != "" {
		q = q.WhereRaw("name LIKE ?", "%"+name+"%")
	}
	if id := api.QueryInt(r, "id"); id > 0 {
		q = q.Where("id", "=", id)
	}
	total, _ := q.Count(r)
	hosts, err := q.OrderByDesc("id").Limit(pageSize).Offset(offset).Get[models.Host](r)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", map[string]any{"total": total, "data": hosts})
}

func All(r *web.Request) *web.Response {
	hosts, err := db.Table("host").OrderByDesc("id").Get[models.Host](r)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", hosts)
}

func Detail(r *web.Request) *web.Response {
	hosts, err := db.Table("host").Where("id", "=", api.PathInt(r, "id")).Limit(1).Get[models.Host](r)
	if err != nil || len(hosts) == 0 {
		return api.Success("操作成功", nil)
	}
	return api.Success("操作成功", hosts[0])
}

func Store(r *web.Request) *web.Response {
	var form hostForm
	if err := r.BindInto(&form); err != nil {
		return api.CommonFailure("表单验证失败")
	}
	form.Name = strings.TrimSpace(form.Name)
	form.Alias = strings.TrimSpace(form.Alias)
	if form.Name == "" || form.Alias == "" || form.Port <= 0 {
		return api.CommonFailure("表单验证失败")
	}

	q := db.Table("host").Where("name", "=", form.Name)
	if form.ID > 0 {
		q = q.Where("id", "!=", form.ID)
	}
	if n, _ := q.Count(r); n > 0 {
		return api.CommonFailure("主机名已存在")
	}

	if form.ID == 0 {
		err := db.Table("host").Insert(r, db.Values{
			"name":   form.Name,
			"alias":  form.Alias,
			"port":   form.Port,
			"remark": form.Remark,
		})
		if err != nil {
			return api.CommonFailure("保存失败")
		}
		return api.Success("保存成功", nil)
	}

	old, _ := db.Table("host").Where("id", "=", form.ID).Limit(1).Get[models.Host](r)
	_, err := db.Table("host").Where("id", "=", form.ID).Update(r, db.Values{
		"name":   form.Name,
		"alias":  form.Alias,
		"port":   form.Port,
		"remark": form.Remark,
	})
	if err != nil {
		return api.CommonFailure("保存失败")
	}
	if len(old) > 0 && (old[0].Name != form.Name || old[0].Port != form.Port) {
		rpc.Release(old[0].Name, old[0].Port)
	}
	scheduler.ReloadHostTasks(r)
	return api.Success("保存成功", nil)
}

func Remove(r *web.Request) *web.Response {
	id := api.PathInt(r, "id")
	if n, _ := db.Table("task_host").Where("host_id", "=", id).Count(r); n > 0 {
		return api.CommonFailure("有任务引用此主机，不能删除")
	}
	hosts, _ := db.Table("host").Where("id", "=", id).Limit(1).Get[models.Host](r)
	_, err := db.Table("host").Where("id", "=", id).Delete(r)
	if err != nil {
		return api.CommonFailure("操作失败")
	}
	if len(hosts) > 0 {
		rpc.Release(hosts[0].Name, hosts[0].Port)
	}
	return api.Success("操作成功", nil)
}

func Ping(r *web.Request) *web.Response {
	hosts, err := db.Table("host").Where("id", "=", api.PathInt(r, "id")).Limit(1).Get[models.Host](r)
	if err != nil || len(hosts) == 0 {
		return api.CommonFailure("主机不存在")
	}
	output, err := rpc.Ping(r, hosts[0].Name, hosts[0].Port)
	if err != nil {
		return api.CommonFailure(fmt.Sprintf("连接失败-%s %s", err.Error(), output))
	}
	return api.Success("连接成功", nil)
}
