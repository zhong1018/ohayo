// Package error 错误处理包.
package error

type errorCode struct {
	code int64
	msg  string
}

func NewErrorCode(c int64, i string) errorCode {
	return errorCode{
		code: c,
		msg:  i,
	}
}
