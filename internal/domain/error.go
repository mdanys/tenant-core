package domain

import (
	"errors"
	"fmt"
)

type Error struct {
	Status  int
	Code    string
	Message string
	Err     error
}

func (e *Error) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
}

func (e *Error) Unwrap() error {
	return e.Err
}

func BadRequest(code, message string, err error) *Error {
	return &Error{Status: 400, Code: code, Message: message, Err: err}
}

func Unauthorized(code, message string, err error) *Error {
	return &Error{Status: 401, Code: code, Message: message, Err: err}
}

func Forbidden(code, message string, err error) *Error {
	return &Error{Status: 403, Code: code, Message: message, Err: err}
}

func NotFound(code, message string, err error) *Error {
	return &Error{Status: 404, Code: code, Message: message, Err: err}
}

func Conflict(code, message string, err error) *Error {
	return &Error{Status: 409, Code: code, Message: message, Err: err}
}

func Internal(code, message string, err error) *Error {
	return &Error{Status: 500, Code: code, Message: message, Err: err}
}

func HasErrorCode(err error, code string) bool {
	var target *Error
	if !errors.As(err, &target) {
		return false
	}
	return target.Code == code
}
