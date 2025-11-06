package error

import errors "ohayo/pkg/error"

var (

	// ErrTxCommitCode ErrTxCommit 数据库事务提交异常
	ErrTxCommitCode = errors.NewErrorCode(221, "transaction commit error")
	// ErrDownloadFileCode ErrDownloadFile 文件下载异常
	ErrDownloadFileCode = errors.NewErrorCode(222, "download file error")
	// ErrUploadFileCode ErrUploadFile 文件上传异常
	ErrUploadFileCode = errors.NewErrorCode(223, "upload file error")
	// ErrUnknownCode ErrUnknown 未知异常
	ErrUnknownCode = errors.NewErrorCode(299, "unknown error")
)
