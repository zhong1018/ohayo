package middleware

import (
	"net/http"

	"ohayo/internal/common/resp"

	"github.com/gin-gonic/gin"
)

// Cors 允许跨域并开放所有接口的OPTIONS方法
func Cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")                 // 这是允许访问所有域
		c.Header("Access-Control-Allow-Methods", "GET,POST,OPTIONS") // 服务器支持的所有跨域请求的方法,为了避免浏览次请求的多次'预检'请求
		c.Header("Access-Control-Allow-Headers", "*")                // 允许所有请求头 让浏览器可以解析
		c.Header("Access-Control-Expose-Headers", "*")               // 跨域关键设置 让浏览器可以解析

		// 放行所有OPTIONS方法
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusOK)
		}

		// 处理请求
		c.Next()
	}
}

// PublicBaseMiddleware
// @Description: 公共路由标识
// @return gin.HandlerFunc
// @since 2024-05-02 22:03:46
func PublicBaseMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Set(`public_router`, true)
		ctx.Next()
	}
}

func userTokenAuthFail(ctx *gin.Context, msg ...string) {
	// 公开路由直接往下运行
	if ctx.GetBool(`public_router`) == true {
		ctx.Next()
		return
	}

	msgStr := `登录信息异常,请重新登录`

	if len(msg) > 0 {
		msgStr = msg[0]
	}

	resp.FailWithMessage(ctx, msgStr)
	ctx.Abort()

	return
}
