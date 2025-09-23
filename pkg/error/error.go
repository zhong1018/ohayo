// Package error 错误处理包.
package error

import (
	"fmt"
)

var (
	// SuccessCode 成功返回码
	SuccessCode = NewErrorCode(1, "操作成功")
	// Success 成功
	Success = New(SuccessCode)
	// ErrUnknownErrorCode 未知错误
	ErrUnknownErrorCode = NewErrorCode(-1, "未知错误")
	// ErrUnknownError 未知错误
	ErrUnknownError = New(ErrUnknownErrorCode)
)

// TErr 错误处理器
type CError struct {
	errorCode
	err error
}

// Error 错误文本
func (e CError) Error() string {
	return e.msg
}

// String
func (e CError) String() string {
	if e.err != nil {
		return e.Error()
	}
	return e.msg
}

// Code
func (e CError) Code() int64 {
	return e.code
}

// Unwrap
func (e CError) Unwrap() error {
	return e.err
}

// warp 包装
func (e CError) Warp(errs ...error) error {
	if len(errs) > 0 {
		err := errs[0]
		if err != nil {
			if e.err == nil {
				e.err = err
			} else {
				e.err = fmt.Errorf("%s[%w]", e.err, err)
			}
		}
		_ = e.Warp(errs[1:]...)
	}
	return e
}

// New 错误格式化
func New(e errorCode) func(e ...error) error {
	return CError{
		e,
		nil,
	}.Warp
}

// ParserErr 错误格式化
func ParserErr(err error) (code int64, info string) {
	switch e := err.(type) {
	case CError:
		return e.code, e.msg
	default:
		ue := ErrUnknownError(err).(CError)
		return ue.code, ue.err.Error()
	}
}
