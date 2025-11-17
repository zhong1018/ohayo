package middleware

import (
	"strconv"

	"ohayo/internal/cache/manage"
	_const "ohayo/internal/common/consts"
	"ohayo/internal/common/resp"
	request "ohayo/internal/request/manage"
	"ohayo/internal/service"
	"ohayo/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/gookit/config/v2"
)

type AdminLoginInfo struct {
	AdminID   int `json:"admin_id"`
	LoginTime int `json:"login_time"`
}

// ManageBaseMiddleware
// @Description:
// @return gin.HandlerFunc
// @since 2025-03-10 14:53:02
func ManageBaseMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {

		manageMaintainSwitch := config.Bool("maintain_switch.manage", false)
		if manageMaintainSwitch == true {
			resp.FailWithCode(ctx, _const.MaintenanceCode, `系统维护中`)
			ctx.Abort()
			return
		}

		// 解析多语言请求头
		language, err := strconv.Atoi(ctx.Request.Header.Get("x-language"))
		if err != nil {
			// 默认使用繁体中文
			language = _const.I18nLanguageZhTw
		}

		header := request.HeaderManager{
			Token:     ctx.Request.Header.Get(`Authorization`),
			UserAgent: ctx.Request.UserAgent(),
			Ip:        utils.IfCond(ctx.Request.Header.Get("True-Client-Ip") != "", ctx.Request.Header.Get("True-Client-Ip"), ctx.ClientIP()).(string),
			IpCountry: utils.IfCond(ctx.Request.Header.Get("cf-ipcountry") != "", ctx.Request.Header.Get("cf-ipcountry"), "world").(string),
		}

		ctx.Set(`header`, header)
		ctx.Set(`lang`, language)
		ctx.Next()
	}
}

func AdminAuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// if env.IsLocal(global.Env) {
		// 	ctx.Next()
		// 	return
		// }
		token := ctx.Request.Header.Get(`token`)

		if token == `` {
			userTokenAuthFail(ctx)
			return
		}

		jwtSalt := config.String("token_jwt_salt.manage", "")
		adminId, adminName, _ := service.NewManageAdminService(ctx, nil).AuthJwtValid(token, jwtSalt)

		tokenValue := manage.NewAdminToken(ctx).GetToken(adminId)
		if tokenValue != token {
			userTokenAuthFail(ctx)
			return
		}

		if err := manage.NewAdminToken(ctx).SetToken(adminId, token); err != nil {
			userTokenAuthFail(ctx)
			return
		}

		ctx.Set(`admin_id`, adminId)
		ctx.Set(`admin_name`, adminName)
		ctx.Next()
	}
}
