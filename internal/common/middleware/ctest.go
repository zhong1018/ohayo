package middleware

import (
	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	"ohayo/pkg/env"

	"github.com/gin-gonic/gin"
)

func CTestLoginMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if env.IsRelease(global.Env) {
			resp.FailWithMessage(ctx, "环境错误")
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}
