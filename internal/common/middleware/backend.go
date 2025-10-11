package middleware

import (
	"ohayo/internal/common/resp"

	gookitConf "github.com/gookit/config/v2"

	"github.com/gin-gonic/gin"
)

func BackendMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if gookitConf.Int(`app.use_backend`) == 0 {
			resp.FailWithMessage(ctx, "无法使用该接口")
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}
