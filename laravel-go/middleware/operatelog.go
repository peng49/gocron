package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/url"
	"strings"

	"go.laravel.com/web"

	"app/models"
	"app/services"
	authsvc "app/support/auth"
)

// OperateLog writes non-GET API requests to the legacy operate_log table.
type OperateLog struct{}

func (OperateLog) Handle(r *web.Request, next web.Next) *web.Response {
	if r.Method == "GET" || r.Method == "HEAD" || r.Method == "OPTIONS" {
		return next(r)
	}
	if strings.HasPrefix(r.URL.Path, "/install") {
		return next(r)
	}

	raw := readAndRestoreBody(r)
	response := next(r)

	username := ""
	secret := ""
	if svc := services.From(r); svc != nil {
		secret = svc.AuthSecret
	}
	if token := r.Header.Get("Auth-Token"); token != "" {
		if claims, err := authsvc.Parse(token, secret); err == nil {
			username = claims.Username
		}
	}

	body, form := parseLogBody(r.Header.Get("Content-Type"), raw)
	payload := map[string]any{
		"Body":   body,
		"Post":   form,
		"Query":  maskMap(valuesToMap(r.URL.Query())),
		"Header": map[string]string{"Content-Type": r.Header.Get("Content-Type")},
	}
	data, _ := json.Marshal(payload)

	if err := models.CreateOperateLog(r, &models.OperateLog{
		Username:   username,
		IP:         r.IP(),
		URI:        r.URL.Path,
		HTTPMethod: r.Method,
		Data:       string(data),
	}); err != nil {
		slog.ErrorContext(r, "写入操作日志失败", "uri", r.URL.Path, "error", err)
	}
	return response
}

func readAndRestoreBody(r *web.Request) []byte {
	if r.Body == nil {
		return nil
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return nil
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	return raw
}

func parseLogBody(contentType string, raw []byte) (string, map[string]any) {
	if len(raw) == 0 {
		return "", map[string]any{}
	}
	lower := strings.ToLower(contentType)
	if strings.Contains(lower, "application/json") {
		var value any
		if err := json.Unmarshal(raw, &value); err != nil {
			return truncate(string(raw), 64<<10), map[string]any{}
		}
		masked := maskValue(value)
		data, _ := json.Marshal(masked)
		return string(data), map[string]any{}
	}
	if strings.Contains(lower, "application/x-www-form-urlencoded") {
		values, _ := url.ParseQuery(string(raw))
		form := maskMap(valuesToMap(values))
		data, _ := json.Marshal(form)
		return string(data), form
	}
	return truncate(string(raw), 64<<10), map[string]any{}
}

func valuesToMap(values url.Values) map[string]any {
	out := make(map[string]any, len(values))
	for key, list := range values {
		if len(list) == 1 {
			out[key] = list[0]
		} else {
			out[key] = list
		}
	}
	return out
}

func maskMap(input map[string]any) map[string]any {
	out := make(map[string]any, len(input))
	for key, value := range input {
		out[key] = maskValueForKey(key, value)
	}
	return out
}

func maskValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		return maskMap(v)
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = maskValue(item)
		}
		return out
	default:
		return v
	}
}

func maskValueForKey(key string, value any) any {
	if strings.Contains(strings.ToLower(key), "password") {
		return "********"
	}
	return maskValue(value)
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}
