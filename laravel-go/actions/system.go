package actions

import (
	"context"
	"encoding/json"

	"app/models"
	"app/support/ldap"
)

type MailForm struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Template string `json:"template"`
}

type MailUser struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func SystemSettings(ctx context.Context) (map[string]string, error) {
	values, err := models.SystemSettings(ctx)
	if err != nil {
		return nil, err
	}
	values["versionId"] = "205"
	return values, nil
}

func UpdateSystem(ctx context.Context, logo, title string) error {
	return models.SetSettings(ctx, "system", map[string]string{
		"logo":  logo,
		"title": title,
	})
}

func Mail(ctx context.Context) (map[string]any, error) {
	rows, err := models.SettingRows(ctx, "mail")
	if err != nil {
		return nil, err
	}
	out := map[string]any{
		"host": "", "port": 0, "user": "", "password": "",
		"mail_users": []MailUser{}, "template": "",
	}
	users := make([]MailUser, 0)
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
			var u MailUser
			_ = json.Unmarshal([]byte(row.Value), &u)
			u.ID = row.ID
			users = append(users, u)
		}
	}
	out["mail_users"] = users
	return out, nil
}

func UpdateMail(ctx context.Context, form MailForm) error {
	body, _ := json.Marshal(map[string]any{
		"host": form.Host, "port": form.Port,
		"user": form.User, "password": form.Password,
	})
	return models.SetSettings(ctx, "mail", map[string]string{
		"server":   string(body),
		"template": form.Template,
	})
}

func Slack(ctx context.Context) (map[string]any, error) {
	rows, err := models.SettingRows(ctx, "slack")
	if err != nil {
		return nil, err
	}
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
	return out, nil
}

func UpdateSlack(ctx context.Context, url, template string) error {
	return models.SetSettings(ctx, "slack", map[string]string{
		"url":      url,
		"template": template,
	})
}

func Webhook(ctx context.Context) map[string]string {
	return map[string]string{
		"url":      models.GetSetting(ctx, "webhook", "url"),
		"template": models.GetSetting(ctx, "webhook", "template"),
	}
}

func UpdateWebhook(ctx context.Context, url, template string) error {
	return models.SetSettings(ctx, "webhook", map[string]string{
		"url":      url,
		"template": template,
	})
}

func Ldap(ctx context.Context) (ldap.Settings, error) {
	return ldap.Load(ctx)
}

func UpdateLdap(ctx context.Context, form ldap.Settings) error {
	return models.SetSettings(ctx, "ldap", map[string]string{
		"enable":               form.Enable,
		"url":                  form.URL,
		"bind_dn":              form.BindDN,
		"bind_password":        form.BindPassword,
		"base_dn":              form.BaseDN,
		"filter_rule":          form.FilterRule,
		"ldap_email_attribute": form.EmailAttribute,
	})
}
