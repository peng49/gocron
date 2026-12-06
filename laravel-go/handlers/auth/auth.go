package auth

import (
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/api"
	authsvc "app/auth"
	"app/ldap"
	"app/models"
	"app/services"
)

type loginForm struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func Login(r *web.Request) *web.Response {
	var form loginForm
	if err := r.BindInto(&form); err != nil {
		return api.CommonFailure("用户名、密码不能为空")
	}
	form.Username = strings.TrimSpace(form.Username)
	if form.Username == "" || form.Password == "" {
		return api.CommonFailure("用户名、密码不能为空")
	}

	users, err := db.Table("user").
		WhereRaw("(name = ? OR email = ?)", form.Username, form.Username).
		Where("status", "=", 1).
		Limit(1).
		Get[models.User](r)
	if err != nil {
		return api.CommonFailure("查询用户失败")
	}

	ldapSettings, _ := ldap.Load(r)
	var user models.User
	if ldapSettings.Enabled() && (len(users) == 0 || users[0].Source == "ldap") {
		ldapUser, ldapErr := ldapSettings.Authenticate(form.Username, form.Password)
		if ldapErr != nil {
			return api.CommonFailure("Ldap验证失败")
		}
		if len(users) == 0 {
			email := strings.TrimSpace(ldapUser.Email)
			if email == "" {
				email = form.Username + "@example.ldap"
			}
			salt := authsvc.NewSalt()
			randomPassword := authsvc.NewSalt() + authsvc.NewSalt()
			now := time.Now()
			id, insertErr := db.Table("user").InsertGetID(r, db.Values{
				"name":     form.Username,
				"password": authsvc.HashPassword(randomPassword, salt),
				"salt":     salt,
				"email":    email,
				"source":   "ldap",
				"created":  now,
				"updated":  now,
				"is_admin": 0,
				"status":   1,
			})
			if insertErr != nil {
				return api.CommonFailure("Ldap关联系统用户失败")
			}
			user = models.User{
				ID:     int(id),
				Name:   form.Username,
				Email:  email,
				Source: "ldap",
				Status: 1,
			}
		} else {
			user = users[0]
		}
	} else {
		if len(users) == 0 || !authsvc.MatchPassword(form.Password, users[0].Salt, users[0].Password) {
			return api.CommonFailure("用户名或密码错误")
		}
		user = users[0]
	}

	_ = db.Table("login_log").Insert(r, db.Values{
		"username": user.Name,
		"ip":       r.IP(),
		"created":  time.Now(),
	})

	secret := ""
	if svc := services.From(r); svc != nil {
		secret = svc.AuthSecret
	}
	token, err := authsvc.Sign(user, secret)
	if err != nil {
		return api.Failure(api.CodeAuth, "认证失败")
	}
	return api.Success("操作成功", map[string]any{
		"token":    token,
		"uid":      user.ID,
		"username": user.Name,
		"is_admin": user.IsAdmin,
	})
}

func UpdateMyPassword(r *web.Request) *web.Response {
	claims := authsvc.From(r.Context())
	if claims == nil {
		return api.Failure(api.CodeAuth, "认证失败")
	}
	oldPassword := api.QueryString(r, "old_password")
	newPassword := api.QueryString(r, "new_password")
	confirm := api.QueryString(r, "confirm_new_password")
	if oldPassword == "" || newPassword == "" || confirm == "" {
		return api.CommonFailure("原密码和新密码均不能为空")
	}
	if newPassword != confirm {
		return api.CommonFailure("两次输入密码不一致")
	}
	if oldPassword == newPassword {
		return api.CommonFailure("原密码与新密码不能相同")
	}
	users, err := db.Table("user").Where("id", "=", claims.UID).Limit(1).Get[models.User](r)
	if err != nil || len(users) == 0 {
		return api.CommonFailure("用户不存在")
	}
	if !authsvc.MatchPassword(oldPassword, users[0].Salt, users[0].Password) {
		return api.CommonFailure("原密码输入错误")
	}
	if err := authsvc.SetPassword(r, claims.UID, newPassword); err != nil {
		return api.CommonFailure("修改失败")
	}
	return api.Success("修改成功", nil)
}
