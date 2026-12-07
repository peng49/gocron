package actions

import (
	"context"
	"strings"

	"app/models"
	"app/support/rpc"
	"app/support/scheduler"
)

type HostForm struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Alias  string `json:"alias"`
	Port   int    `json:"port"`
	Remark string `json:"remark"`
}

func SaveHost(ctx context.Context, form HostForm) error {
	name := strings.TrimSpace(form.Name)
	alias := strings.TrimSpace(form.Alias)
	if name == "" || alias == "" || form.Port <= 0 {
		return invalid("表单验证失败")
	}

	exists, err := models.HostNameExists(ctx, name, form.ID)
	if err != nil {
		return err
	}
	if exists {
		return invalid("主机名已存在")
	}

	host := models.Host{
		ID:     form.ID,
		Name:   name,
		Alias:  alias,
		Port:   form.Port,
		Remark: form.Remark,
	}
	if form.ID == 0 {
		return models.InsertHost(ctx, &host)
	}

	old, oldErr := models.FindHost(ctx, form.ID)
	if err := models.UpdateHost(ctx, &host); err != nil {
		return err
	}
	if oldErr == nil && (old.Name != host.Name || old.Port != host.Port) {
		rpc.Release(old.Name, old.Port)
	}
	scheduler.ReloadHostTasks(ctx)
	return nil
}

func RemoveHost(ctx context.Context, id int) error {
	count, err := models.TaskHostCount(ctx, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return invalid("有任务引用此主机，不能删除")
	}

	host, findErr := models.FindHost(ctx, id)
	if err := models.DeleteHost(ctx, id); err != nil {
		return err
	}
	if findErr == nil {
		rpc.Release(host.Name, host.Port)
	}
	return nil
}

func PingHost(ctx context.Context, id int) (string, error) {
	host, err := models.FindHost(ctx, id)
	if err != nil {
		return "", err
	}
	return rpc.Ping(ctx, host.Name, host.Port)
}
