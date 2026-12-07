package actions

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"app/models"
	"app/services"
	authsvc "app/support/auth"
	"app/support/ldap"
)

type LoginForm struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResult struct {
	Token    string `json:"token"`
	UID      int    `json:"uid"`
	Username string `json:"username"`
	IsAdmin  int8   `json:"is_admin"`
}

func Login(ctx context.Context, form LoginForm, ip string) (LoginResult, error) {
	username := strings.TrimSpace(form.Username)
	if username == "" || form.Password == "" {
		return LoginResult{}, invalid("用户名、密码不能为空")
	}

	found, findErr := models.FindLoginUser(ctx, username)
	if findErr != nil && !errors.Is(findErr, models.ErrNotFound) {
		return LoginResult{}, findErr
	}

	ldapSettings, _ := ldap.Load(ctx)
	var user models.User
	if ldapSettings.Enabled() && (errors.Is(findErr, models.ErrNotFound) || found.Source == "ldap") {
		ldapUser, err := ldapSettings.Authenticate(username, form.Password)
		if err != nil {
			return LoginResult{}, invalid("Ldap验证失败")
		}
		if errors.Is(findErr, models.ErrNotFound) {
			email := strings.TrimSpace(ldapUser.Email)
			if email == "" {
				email = username + "@example.ldap"
			}
			salt := authsvc.NewSalt()
			randomPassword := authsvc.NewSalt() + authsvc.NewSalt()
			user = models.User{
				Name:     username,
				Password: authsvc.HashPassword(randomPassword, salt),
				Salt:     salt,
				Email:    email,
				Source:   "ldap",
				Status:   1,
			}
			if err := models.InsertUser(ctx, &user); err != nil {
				return LoginResult{}, invalid("Ldap关联系统用户失败")
			}
		} else {
			user = found
		}
	} else {
		if errors.Is(findErr, models.ErrNotFound) || !authsvc.MatchPassword(form.Password, found.Salt, found.Password) {
			return LoginResult{}, invalid("用户名或密码错误")
		}
		user = found
	}

	if err := models.CreateLoginLog(ctx, user.Name, ip); err != nil {
		slog.ErrorContext(ctx, "写入登录日志失败", "username", user.Name, "error", err)
	}

	secret := ""
	if svc := services.From(ctx); svc != nil {
		secret = svc.AuthSecret
	}
	token, err := authsvc.Sign(user, secret)
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{
		Token:    token,
		UID:      user.ID,
		Username: user.Name,
		IsAdmin:  user.IsAdmin,
	}, nil
}

func ChangePassword(ctx context.Context, uid int, oldPassword, newPassword, confirm string) error {
	if oldPassword == "" || newPassword == "" || confirm == "" {
		return invalid("原密码和新密码均不能为空")
	}
	if newPassword != confirm {
		return invalid("两次输入密码不一致")
	}
	if oldPassword == newPassword {
		return invalid("原密码与新密码不能相同")
	}

	user, err := models.FindUser(ctx, uid)
	if err != nil {
		return invalid("用户不存在")
	}
	if !authsvc.MatchPassword(oldPassword, user.Salt, user.Password) {
		return invalid("原密码输入错误")
	}
	return authsvc.SetPassword(ctx, uid, newPassword)
}
