package internal

import (
	"fmt"

	"ohayo/internal/router/cron"
	"ohayo/internal/router/manage"
	"ohayo/internal/router/mapp"

	"github.com/gin-gonic/gin"
	gookitConf "github.com/gookit/config/v2"
	"github.com/urfave/cli"

	"ohayo/internal/common/global"
	"ohayo/internal/common/middleware"
	"ohayo/pkg/env"
	"ohayo/pkg/http"
	"ohayo/pkg/router"
)

// Run
// @Description:
func Run(ctx *cli.Context) {

	route := initRouter(ctx)
	InitServer(ctx, route)
}

// initRouter
// @Description: 初始化路由
// @param ctx
// @return *router.Router
// @since 2022-11-24 17:53:36
func initRouter(ctx *cli.Context) *router.Router {

	r := &router.Router{}
	r.Router = gin.New() // 不使用gin.Default() 自定义 重写一些中间件

	global.Env = ctx.String(`e`)
	if env.IsRelease(global.Env) {
		r.Router.Use(gin.Logger(), middleware.RecoveryMiddleware())
	} else if env.IsTest(global.Env) || env.IsLocal(global.Env) {
		r.Router.Use(middleware.RecoveryMiddleware())
	}

	// 健康检测
	r.Router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, "pong")
	})

	switch ctx.String(`g`) {
	case `manage`:
		r.Router.Use(middleware.Cors(), middleware.ManageBaseMiddleware())
		r.IncludeRouter(`/`,
			manage.AuthRouter,
		)

		// 需鉴权接口
		r.Router.Use(middleware.AdminAuthMiddleware())
		r.IncludeRouter(`/`,
			manage.AdminRouter,
		)
	case `cron`:
		r.IncludeRouter(`/`,
			cron.ActivityRouter,
			cron.ShellRouter,
		)
	case `mapp`:
		r.Router.Use(middleware.Cors(), middleware.AppBaseMiddleware())
		// 对外开放接口
		r.IncludeRouter(`/`,
			mapp.AuthRouter,
			mapp.CallbackRouter,
			mapp.CTestRouter,
			mapp.ConfigRouter,
			mapp.BackendRouter,
			mapp.PublicActivityRouter, // 公开的活动接口（无需认证）
		)
		r.Router.Use(middleware.UserAuthMiddleware())
		r.IncludeRouter(`/`,
			mapp.UserRouter,
			mapp.ActivityRouter, // 需要认证的活动接口
			mapp.BannerRouter,
			mapp.CommonRouter,
		)
	}

	return r
}

// InitServer
// @Description:
func InitServer(ctx *cli.Context, route *router.Router) {
	address := fmt.Sprintf(`:%d`, gookitConf.Int(`app.port.`+ctx.String(`g`), 8090))
	http.InitServer(address, route.GetRouter())
}
