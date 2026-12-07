package actions

import (
	"context"
	"strings"

	"app/models"
	authsvc "app/support/auth"
)

type UserForm struct {
	ID              int    `json:"id"`
	Name            string `json:"name"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
	Email           string `json:"email"`
	IsAdmin         int8   `json:"is_admin"`
	Status          int8   `json:"status"`
}

func SaveUser(ctx context.Context, form UserForm) error {
	name := strings.TrimSpace(form.Name)
	email := strings.TrimSpace(form.Email)
	if name == "" || email == "" {
		return invalid("用户名、邮箱不能为空")
	}

	nameExists, err := models.UserNameExists(ctx, name, form.ID)
	if err != nil {
		return err
	}
	if nameExists {
		return invalid("用户名已存在")
	}
	emailExists, err := models.UserEmailExists(ctx, email, form.ID)
	if err != nil {
		return err
	}
	if emailExists {
		return invalid("邮箱已存在")
	}

	if form.ID == 0 {
		if form.Password == "" || form.Password != form.ConfirmPassword {
			return invalid("两次密码输入不一致")
		}
		salt := authsvc.NewSalt()
		user := models.User{
			Name:     name,
			Password: authsvc.HashPassword(form.Password, salt),
			Salt:     salt,
			Email:    email,
			Source:   "system",
			IsAdmin:  form.IsAdmin,
			Status:   form.Status,
		}
		return models.InsertUser(ctx, &user)
	}

	user := models.User{
		ID:      form.ID,
		Name:    name,
		Email:   email,
		IsAdmin: form.IsAdmin,
		Status:  form.Status,
	}
	return models.UpdateUser(ctx, &user)
}

func RemoveUser(ctx context.Context, id int) error {
	return models.DeleteUser(ctx, id)
}

func SetUserStatus(ctx context.Context, id int, status int8) error {
	return models.SetUserStatus(ctx, id, status)
}

func UpdateUserPassword(ctx context.Context, id int, newPassword, confirm string) error {
	if newPassword == "" || confirm == "" {
		return invalid("请输入密码")
	}
	if newPassword != confirm {
		return invalid("两次输入密码不一致")
	}
	return authsvc.SetPassword(ctx, id, newPassword)
}
