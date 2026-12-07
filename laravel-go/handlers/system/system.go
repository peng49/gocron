package system

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/api"
	"app/support/ldap"
)

func Index(r *web.Request) *web.Response {
	values, err := actions.SystemSettings(r)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", values)
}

func Update(r *web.Request) *web.Response {
	if err := actions.UpdateSystem(r, r.FormValue("logo"), r.FormValue("title")); err != nil {
		return api.FailureFrom(err, "操作失败")
	}
	return api.Success("操作成功", nil)
}

func LoginLogs(r *web.Request) *web.Response {
	page, pageSize, _ := api.Page(r)
	logs, total, err := models.ListLoginLogs(r, page, pageSize)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", map[string]any{"total": total, "data": logs})
}

func Mail(r *web.Request) *web.Response {
	out, err := actions.Mail(r)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", out)
}

func UpdateMail(r *web.Request) *web.Response {
	var form actions.MailForm
	if err := r.BindInto(&form); err != nil {
		return api.CommonFailure("表单验证失败")
	}
	if err := actions.UpdateMail(r, form); err != nil {
		return api.FailureFrom(err, "保存失败")
	}
	return api.Success("操作成功", nil)
}

func Slack(r *web.Request) *web.Response {
	out, err := actions.Slack(r)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	return api.Success("操作成功", out)
}

func UpdateSlack(r *web.Request) *web.Response {
	if err := actions.UpdateSlack(r, r.FormValue("url"), r.FormValue("template")); err != nil {
		return api.FailureFrom(err, "保存失败")
	}
	return api.Success("操作成功", nil)
}

func Webhook(r *web.Request) *web.Response {
	return api.Success("操作成功", actions.Webhook(r))
}

func UpdateWebhook(r *web.Request) *web.Response {
	if err := actions.UpdateWebhook(r, r.FormValue("url"), r.FormValue("template")); err != nil {
		return api.FailureFrom(err, "保存失败")
	}
	return api.Success("操作成功", nil)
}

func Ldap(r *web.Request) *web.Response {
	values, err := actions.Ldap(r)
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
	if err := actions.UpdateLdap(r, form); err != nil {
		return api.FailureFrom(err, "保存失败")
	}
	return api.Success("操作成功", nil)
}
