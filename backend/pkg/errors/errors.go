package errors

import "errors"

// Sentinel errors — Service 层返回这些语义化错误，
// API 层通过 HTTPStatus() 统一映射到 HTTP 状态码。
var (
	ErrConflict     = errors.New("resource conflict")
	ErrForbidden    = errors.New("access forbidden")
	ErrNotFound     = errors.New("resource not found")
	ErrUnauthorized = errors.New("authentication required")
	ErrBadRequest   = errors.New("invalid request")
	ErrInternal     = errors.New("internal server error")
)

// HTTPStatus 将语义化错误映射到 HTTP 状态码
func HTTPStatus(err error) int {
	switch {
	case errors.Is(err, ErrConflict):
		return 409
	case errors.Is(err, ErrForbidden):
		return 403
	case errors.Is(err, ErrNotFound):
		return 404
	case errors.Is(err, ErrUnauthorized):
		return 401
	case errors.Is(err, ErrBadRequest):
		return 400
	default:
		return 500
	}
}
