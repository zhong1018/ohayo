package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	errors "ohayo/pkg/error"
	"ohayo/pkg/feishu_msg"

	"ohayo/pkg/wslogger"

	"github.com/gin-gonic/gin"
)

// RecoveryMiddleware 捕获所有panic，并且返回错误信息
func RecoveryMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {
		defer func() {

			if err := recover(); err != nil {
				// 先做一下日志记录 zap.String("stack", string(debug.Stack())  目前先忽略堆栈
				wslogger.Errorf("system panic: %v, stark: %v", err, string(debug.Stack()))

				errMsg := fmt.Sprintf("system panic: %v, stark: %v", err, string(debug.Stack()))
				feishu_msg.SendMsgSync(errMsg)

				if gin.Mode() == gin.ReleaseMode {
					errMsg = "系统异常,我们正在全力修复"
				}

				code, _ := errors.ParserErr(errors.ErrUnknownError())
				c.JSON(http.StatusInternalServerError, gin.H{
					"code": code,
					"msg":  errMsg,
					"data": map[string]interface{}{},
				})
				c.Abort()
			}
		}()

		c.Next()
	}
}
