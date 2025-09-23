package error

import (
	errors "ohayo/pkg/error"
)

var (
	// ErrTxCommit 数据库事务提交异常
	ErrTxCommit = errors.New(ErrTxCommitCode)
	// ErrDownloadFile 文件下载异常
	ErrDownloadFile = errors.New(ErrDownloadFileCode)
	// ErrUploadFile 文件上传异常
	ErrUploadFile = errors.New(ErrUploadFileCode)
	// ErrUnknown 未知异常
	ErrUnknown = errors.New(ErrUnknownCode)
)
