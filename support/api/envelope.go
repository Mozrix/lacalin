// Package api renders the application's JSON responses in one envelope so the
// API client can parse every success and every guard rejection the same way:
// {"status": ..., "message": ..., "data": ..., "error": ...}.
package api

import (
	"net/http"

	"go.laravel.com/web"
)

// Envelope is the JSON body every endpoint returns. Data carries the payload on
// success, Error describes why a request was rejected.
type Envelope struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

func OK(data any) *web.Response {
	return web.JSON(Envelope{Status: "success", Message: "OK", Data: data})
}

func Created(data any) *web.Response {
	return web.JSON(Envelope{Status: "success", Message: "Created", Data: data}).WithStatus(http.StatusCreated)
}

func Unauthorized(message string) *web.Response {
	return failure(http.StatusUnauthorized, message)
}

func Forbidden(message string) *web.Response {
	return failure(http.StatusForbidden, message)
}

func NotFound(message string) *web.Response {
	return failure(http.StatusNotFound, message)
}

func Conflict(message string) *web.Response {
	return failure(http.StatusConflict, message)
}

func failure(status int, message string) *web.Response {
	return web.JSON(Envelope{Status: "error", Message: message, Error: message}).WithStatus(status)
}
