package user

import (
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/api"
	authsvc "app/auth"
	"app/models"
)

type userForm struct {
	ID              int    `json:"id"`
	Name            string `json:"name"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
	Email           string `json:"email"`
	IsAdmin         int8   `json:"is_admin"`
	Status          int8   `json:"status"`
}

func Index(r *web.Request) *web.Response {
	_, pageSize, offset := api.Page(r)
	users, err := db.Table("user").OrderByDesc("id").Limit(pageSize).Offset(offset).Get[models.User](r)
	if err != nil {
		return api.CommonFailure("加载失败")
	}
	total, _ := db.Table("user").Count(r)
	return api.Success("操作成功", map[string]any{"total": total, "data": users})
}

func Detail(r *web.Request) *web.Response {
	users, err := db.Table("user").Where("id", "=", api.PathInt(r, "id")).Limit(1).Get[models.User](r)
	if err != nil || len(users) == 0 {
		return api.Success("操作成功", nil)
	}
	return api.Success("操作成功", users[0])
}

func Store(r *web.Request) *web.Response {
	var form userForm
	if err := r.BindInto(&form); err != nil {
		return api.CommonFailure("表单验证失败")
	}
	form.Name = strings.TrimSpace(form.Name)
	form.Email = strings.TrimSpace(form.Email)
	if form.Name == "" || form.Email == "" {
		return api.CommonFailure("用户名、邮箱不能为空")
	}

	q := db.Table("user").Where("name", "=", form.Name)
	if form.ID > 0 {
		q = q.Where("id", "!=", form.ID)
	}
	if n, _ := q.Count(r); n > 0 {
		return api.CommonFailure("用户名已存在")
	}
	q = db.Table("user").Where("email", "=", form.Email)
	if form.ID > 0 {
		q = q.Where("id", "!=", form.ID)
	}
	if n, _ := q.Count(r); n > 0 {
		return api.CommonFailure("邮箱已存在")
	}

	now := time.Now()
	if form.ID == 0 {
		if form.Password == "" || form.Password != form.ConfirmPassword {
			return api.CommonFailure("两次密码输入不一致")
		}
		salt := authsvc.NewSalt()
		_, err := db.Table("user").InsertGetID(r, db.Values{
			"name":     form.Name,
			"password": authsvc.HashPassword(form.Password, salt),
			"salt":     salt,
			"email":    form.Email,
			"source":   "system",
			"created":  now,
			"updated":  now,
			"is_admin": form.IsAdmin,
			"status":   form.Status,
		})
		if err != nil {
			return api.CommonFailure("添加失败")
		}
		return api.Success("保存成功", nil)
	}

	_, err := db.Table("user").Where("id", "=", form.ID).Update(r, db.Values{
		"name":     form.Name,
		"email":    form.Email,
		"status":   form.Status,
		"is_admin": form.IsAdmin,
		"updated":  now,
	})
	if err != nil {
		return api.CommonFailure("修改失败")
	}
	return api.Success("保存成功", nil)
}

func Remove(r *web.Request) *web.Response {
	_, err := db.Table("user").Where("id", "=", api.PathInt(r, "id")).Delete(r)
	if err != nil {
		return api.CommonFailure("操作失败")
	}
	return api.Success("操作成功", nil)
}

func Enable(r *web.Request) *web.Response  { return setStatus(r, 1) }
func Disable(r *web.Request) *web.Response { return setStatus(r, 0) }

func setStatus(r *web.Request, status int8) *web.Response {
	_, err := db.Table("user").Where("id", "=", api.PathInt(r, "id")).Update(r, db.Values{
		"status":  status,
		"updated": time.Now(),
	})
	if err != nil {
		return api.CommonFailure("操作失败")
	}
	return api.Success("操作成功", nil)
}

func UpdatePassword(r *web.Request) *web.Response {
	newPassword := api.QueryString(r, "new_password")
	confirm := api.QueryString(r, "confirm_new_password")
	if newPassword == "" || confirm == "" {
		return api.CommonFailure("请输入密码")
	}
	if newPassword != confirm {
		return api.CommonFailure("两次输入密码不一致")
	}
	if err := authsvc.SetPassword(r, api.PathInt(r, "id"), newPassword); err != nil {
		return api.CommonFailure("修改失败")
	}
	return api.Success("修改成功", nil)
}
