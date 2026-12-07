package ldap

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	ldapv3 "github.com/go-ldap/ldap/v3"

	"app/models"
)

// Settings mirrors the legacy setting rows stored with code = "ldap".
type Settings struct {
	Enable         string `json:"enable"`
	URL            string `json:"url"`
	BindDN         string `json:"bind_dn"`
	BindPassword   string `json:"bind_password"`
	BaseDN         string `json:"base_dn"`
	FilterRule     string `json:"filter_rule"`
	EmailAttribute string `json:"ldap_email_attribute"`
}

func (s Settings) Enabled() bool {
	return s.Enable == "1"
}

// Load reads the LDAP settings from the setting table.
func Load(ctx context.Context) (Settings, error) {
	rows, err := models.SettingRows(ctx, "ldap")
	if err != nil {
		return Settings{}, err
	}
	out := Settings{FilterRule: "(uid=%s)", EmailAttribute: "mail"}
	for _, row := range rows {
		switch row.Key {
		case "enable":
			out.Enable = row.Value
		case "url":
			out.URL = row.Value
		case "bind_dn":
			out.BindDN = row.Value
		case "bind_password":
			out.BindPassword = row.Value
		case "base_dn":
			out.BaseDN = row.Value
		case "filter_rule":
			out.FilterRule = row.Value
		case "ldap_email_attribute":
			out.EmailAttribute = row.Value
		}
	}
	return out, nil
}

type User struct {
	DN    string
	Email string
}

// Authenticate binds as the configured service account, finds exactly one
// matching user, then verifies the user's own password.
func (s Settings) Authenticate(username, password string) (*User, error) {
	if !s.Enabled() {
		return nil, errors.New("LDAP未启用")
	}
	if strings.TrimSpace(s.URL) == "" || strings.TrimSpace(s.BaseDN) == "" {
		return nil, errors.New("LDAP配置不完整")
	}
	if password == "" {
		return nil, errors.New("密码不能为空")
	}

	conn, err := ldapv3.DialURL(s.URL, ldapv3.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}))
	if err != nil {
		return nil, fmt.Errorf("连接LDAP失败: %w", err)
	}
	defer conn.Close()

	if err := conn.Bind(s.BindDN, s.BindPassword); err != nil {
		return nil, fmt.Errorf("LDAP管理员绑定失败: %w", err)
	}

	filter := s.FilterRule
	if strings.TrimSpace(filter) == "" {
		filter = "(uid=%s)"
	}
	filter = fmt.Sprintf(filter, ldapv3.EscapeFilter(username))

	attributes := []string{"dn", "uid", "cn", "sn"}
	if s.EmailAttribute != "" {
		attributes = append(attributes, s.EmailAttribute)
	}
	req := ldapv3.NewSearchRequest(
		s.BaseDN,
		ldapv3.ScopeWholeSubtree,
		ldapv3.NeverDerefAliases,
		0, 0, false,
		filter,
		attributes,
		nil,
	)
	result, err := conn.Search(req)
	if err != nil {
		return nil, fmt.Errorf("LDAP查询失败: %w", err)
	}
	if len(result.Entries) != 1 {
		return nil, errors.New("LDAP用户不存在或存在多个对应用户")
	}

	entry := result.Entries[0]
	if err := conn.Bind(entry.DN, password); err != nil {
		return nil, errors.New("LDAP密码错误")
	}

	email := ""
	if s.EmailAttribute != "" {
		email = entry.GetAttributeValue(s.EmailAttribute)
	}
	return &User{DN: entry.DN, Email: email}, nil
}
