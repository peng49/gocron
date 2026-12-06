package api

import "go.laravel.com/web"

// Response is the JSON envelope the original gocron frontend expects. HTTP
// status stays 200 for business failures; clients read the code field.
type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

const (
	CodeSuccess      = 0
	CodeFailure      = 1
	CodeUnauthorized = 403
	CodeAuth         = 401
	CodeNotFound     = 404
	CodeServer       = 500
	CodeNotInstalled = 801
)

func Success(message string, data any) *web.Response {
	return web.JSON(Response{Code: CodeSuccess, Message: message, Data: data})
}

func Failure(code int, message string) *web.Response {
	return web.JSON(Response{Code: code, Message: message})
}

func CommonFailure(message string) *web.Response {
	return Failure(CodeFailure, message)
}
