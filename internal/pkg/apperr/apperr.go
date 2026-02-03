package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError：统一错误模型。
// 注意：HTTPStatus 和 Cause 不应出现在 JSON 中。
type AppError struct {
	HTTPStatus int    `json:"-"`
	Code       int    `json:"code"`
	Message    string `json:"message"`
	Detail     any    `json:"detail,omitempty"`
	Cause      error  `json:"-"`
}

func New(httpStatus, code int, message string, detail any) *AppError {
	if httpStatus == 0 {
		httpStatus = http.StatusInternalServerError
	}
	if message == "" {
		message = http.StatusText(httpStatus)
	}
	return &AppError{
		HTTPStatus: httpStatus,
		Code:       code,
		Message:    message,
		Detail:     detail,
	}
}

func Wrap(err error, httpStatus, code int, message string, detail any) *AppError {
	if err == nil {
		return New(httpStatus, code, message, detail)
	}
	ae := New(httpStatus, code, message, detail)
	ae.Cause = err
	return ae
}

func (e *AppError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Cause != nil {
		return fmt.Sprintf("code=%d status=%d msg=%s cause=%v", e.Code, e.HTTPStatus, e.Message, e.Cause)
	}
	return fmt.Sprintf("code=%d status=%d msg=%s", e.Code, e.HTTPStatus, e.Message)
}

func (e *AppError) Unwrap() error { return e.Cause }

func As(err error) (*AppError, bool) {
	var ae *AppError
	if errors.As(err, &ae) {
		return ae, true
	}
	return nil, false
}

func HTTPStatusOf(err error, def int) int {
	if ae, ok := As(err); ok && ae.HTTPStatus != 0 {
		return ae.HTTPStatus
	}
	if def == 0 {
		return http.StatusInternalServerError
	}
	return def
}

func CodeOf(err error, def int) int {
	if ae, ok := As(err); ok && ae.Code != 0 {
		return ae.Code
	}
	return def
}

func MessageOf(err error, def string) string {
	if ae, ok := As(err); ok && ae.Message != "" {
		return ae.Message
	}
	return def
}
