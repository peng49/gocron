package system

import (
	"encoding/json"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/api"
	"app/ldap"
	"app/models"
	"app/settings"
)

func Index(r *web.Request) *web.Response {
	values, err := settings.System(r)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	values["versionId"] = "205"
	return api.Success("操作成功", values)
}

func Update(r *web.Request) *web.Response {
	_ = settings.Set(r, "system", "logo", r.FormValue("logo"))
	_ = settings.Set(r, "system", "title", r.FormValue("title"))
	return api.Success("操作成功", nil)
}

func LoginLogs(r *web.Request) *web.Response {
	_, pageSize, offset := api.Page(r)
	logs, err := db.Table("login_log").OrderByDesc("id").Limit(pageSize).Offset(offset).Get[models.LoginLog](r)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	total, _ := db.Table("login_log").Count(r)
	return api.Success("操作成功", map[string]any{"total": total, "data": logs})
}

type mailForm struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Template string `json:"template"`
}

type mailUser struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func Mail(r *web.Request) *web.Response {
	rows, _ := settings.Rows(r, "mail")
	out := map[string]any{
		"host": "", "port": 0, "user": "", "password": "",
		"mail_users": []mailUser{}, "template": "",
	}
	users := make([]mailUser, 0)
	for _, row := range rows {
		switch row.Key {
		case "server":
			var server map[string]any
			_ = json.Unmarshal([]byte(row.Value), &server)
			for k, v := range server {
				out[k] = v
			}
		case "template":
			out["template"] = row.Value
		case "user":
			var u mailUser
			_ = json.Unmarshal([]byte(row.Value), &u)
			u.ID = row.ID
			users = append(users, u)
		}
	}
	out["mail_users"] = users
	return api.Success("操作成功", out)
}

func UpdateMail(r *web.Request) *web.Response {
	var form mailForm
	if err := r.BindInto(&form); err != nil {
		return api.CommonFailure("表单验证失败")
	}
	body, _ := json.Marshal(map[string]any{
		"host": form.Host, "port": form.Port,
		"user": form.User, "password": form.Password,
	})
	_ = settings.Set(r, "mail", "server", string(body))
	_ = settings.Set(r, "mail", "template", form.Template)
	return api.Success("操作成功", nil)
}

func Slack(r *web.Request) *web.Response {
	rows, _ := settings.Rows(r, "slack")
	out := map[string]any{"url": "", "template": "", "channels": []map[string]any{}}
	channels := make([]map[string]any, 0)
	for _, row := range rows {
		switch row.Key {
		case "url":
			out["url"] = row.Value
		case "template":
			out["template"] = row.Value
		default:
			channels = append(channels, map[string]any{"id": row.ID, "name": row.Value})
		}
	}
	out["channels"] = channels
	return api.Success("操作成功", out)
}

func UpdateSlack(r *web.Request) *web.Response {
	_ = settings.Set(r, "slack", "url", r.FormValue("url"))
	_ = settings.Set(r, "slack", "template", r.FormValue("template"))
	return api.Success("操作成功", nil)
}

func Webhook(r *web.Request) *web.Response {
	return api.Success("操作成功", map[string]string{
		"url":      settings.Get(r, "webhook", "url"),
		"template": settings.Get(r, "webhook", "template"),
	})
}

func UpdateWebhook(r *web.Request) *web.Response {
	_ = settings.Set(r, "webhook", "url", r.FormValue("url"))
	_ = settings.Set(r, "webhook", "template", r.FormValue("template"))
	return api.Success("操作成功", nil)
}

func Ldap(r *web.Request) *web.Response {
	values, err := ldap.Load(r)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", values)
}

func UpdateLdap(r *web.Request) *web.Response {
	var form ldap.Settings
	if err := r.BindInto(&form); err != nil {
		return api.CommonFailure("表单验证失败")
	}
	values := map[string]string{
		"enable":               form.Enable,
		"url":                  form.URL,
		"bind_dn":              form.BindDN,
		"bind_password":        form.BindPassword,
		"base_dn":              form.BaseDN,
		"filter_rule":          form.FilterRule,
		"ldap_email_attribute": form.EmailAttribute,
	}
	for key, value := range values {
		if err := settings.Set(r, "ldap", key, value); err != nil {
			return api.CommonFailure("保存失败")
		}
	}
	return api.Success("操作成功", nil)
}
