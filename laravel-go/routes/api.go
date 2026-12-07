package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	authhandler "app/handlers/auth"
	"app/handlers/dashboard"
	"app/handlers/host"
	"app/handlers/install"
	"app/handlers/process"
	"app/handlers/project"
	"app/handlers/system"
	"app/handlers/task"
	"app/handlers/tasklog"
	"app/handlers/user"
	"app/middleware"
)

func API(route *routing.Router, cfg *config.Config) {
	// Every non-GET API request is written to operate_log, including login.
	logged := route.Middleware(middleware.OperateLog{})

	// Public endpoints.
	logged.Get("/install/status", install.Status)
	logged.Post("/user/login", authhandler.Login)

	// Any logged-in user.
	authed := logged.Middleware(middleware.Auth{})
	authed.Get("/dashboard", dashboard.Index)
	authed.Post("/user/editMyPassword", authhandler.UpdateMyPassword)

	authed.Get("/task", task.Index)
	authed.Get("/task/log", tasklog.Index)
	authed.Get("/task/{id}", task.Detail)

	authed.Get("/host", host.Index)
	authed.Get("/host/all", host.All)
	authed.Get("/host/{id}", host.Detail)
	authed.Get("/host/ping/{id}", host.Ping)

	authed.Get("/project", project.Index)
	authed.Get("/project/all", project.All)

	authed.Get("/process", process.Index)
	authed.Get("/process/{id}", process.Get)

	// Admin-only endpoints.
	admin := authed.Middleware(middleware.RequireAdmin{})
	admin.Get("/user", user.Index)
	admin.Get("/user/{id}", user.Detail)
	admin.Post("/user/store", user.Store)
	admin.Post("/user/remove/{id}", user.Remove)
	admin.Post("/user/enable/{id}", user.Enable)
	admin.Post("/user/disable/{id}", user.Disable)
	admin.Post("/user/editPassword/{id}", user.UpdatePassword)

	admin.Post("/task/store", task.Store)
	admin.Post("/task/remove/{id}", task.Remove)
	admin.Post("/task/enable/{id}", task.Enable)
	admin.Post("/task/disable/{id}", task.Disable)
	admin.Get("/task/run/{id}", task.Run)
	admin.Post("/task/log/clear", tasklog.Clear)
	admin.Post("/task/log/stop", tasklog.Stop)

	admin.Post("/host/store", host.Store)
	admin.Post("/host/remove/{id}", host.Remove)

	admin.Post("/project", project.Store)

	admin.Post("/process/store", process.Store)
	admin.Post("/process/start/{id}", process.Start)
	admin.Post("/process/stop/{id}", process.Stop)
	admin.Post("/process/restart/{id}", process.Restart)
	admin.Post("/process/enable/{id}", process.Enable)
	admin.Post("/process/disable/{id}", process.Disable)

	admin.Get("/system/setting", system.Index)
	admin.Post("/system/setting", system.Update)
	admin.Get("/system/login-log", system.LoginLogs)
	admin.Get("/system/mail", system.Mail)
	admin.Post("/system/mail/update", system.UpdateMail)
	admin.Get("/system/slack", system.Slack)
	admin.Post("/system/slack/update", system.UpdateSlack)
	admin.Get("/system/webhook", system.Webhook)
	admin.Post("/system/webhook/update", system.UpdateWebhook)
	admin.Get("/system/ldap", system.Ldap)
	admin.Post("/system/ldap/update", system.UpdateLdap)

	// API v1 kept for compatibility.
	admin.Post("/v1/tasklog/remove/{id}", tasklog.Remove)
	admin.Post("/v1/task/enable/{id}", task.Enable)
	admin.Post("/v1/task/disable/{id}", task.Disable)
}
