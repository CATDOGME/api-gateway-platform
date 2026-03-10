package service

import "fmt"

type svcError struct {
	status int
	code   string
	msg    string
	err    error
}

func (e *svcError) Error() string {
	if e == nil {
		return ""
	}
	if e.err != nil {
		return fmt.Sprintf("%s: %v", e.msg, e.err)
	}
	return e.msg
}

func (e *svcError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.err
}

func (e *svcError) StatusCode() int { return e.status }
func (e *svcError) Code() string    { return e.code }
func (e *svcError) Message() string { return e.msg }

func newSvcError(status int, code, msg string, err error) error {
	return &svcError{
		status: status,
		code:   code,
		msg:    msg,
		err:    err,
	}
}
