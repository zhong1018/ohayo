package middleware

import (
	"strconv"

	cache "ohayo/internal/cache/common"
	_const "ohayo/internal/common/consts"
	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	"ohayo/internal/model"
	request "ohayo/internal/request/mapp"
	"ohayo/internal/service"
	"ohayo/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/gofrs/uuid"
	"github.com/golang-module/carbon/v2"
	"github.com/gookit/config/v2"
)

/**
@Description:
@Author: MingQun Zhang
@Date: 2022/11/21
**/

// AppBaseMiddleware
// @Description:
func AppBaseMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {

		appMaintainSwitch := config.Bool("maintain_switch.mapp", false)
		if appMaintainSwitch == true {
			resp.FailWithCode(ctx, _const.MaintenanceCode, `系统维护中`)
			ctx.Abort()
			return
		}

		timeStr := ctx.Request.Header.Get(`time`)
		timer, err := strconv.Atoi(timeStr)
		if err != nil {
			timer = int(carbon.Now().TimestampMilli())
		}

		language, _ := strconv.Atoi(ctx.Request.Header.Get("x-language"))

		header := request.HeaderManager{
			Token:      ctx.Request.Header.Get(`x-token`),
			UserAgent:  ctx.Request.UserAgent(),
			Ip:         utils.IfCond(ctx.Request.Header.Get("True-Client-Ip") != "", ctx.Request.Header.Get("True-Client-Ip"), ctx.ClientIP()).(string),
			Time:       timer,
			IpCountry:  utils.IfCond(ctx.Request.Header.Get("cf-ipcountry") != "", ctx.Request.Header.Get("cf-ipcountry"), "world").(string),
			DeviceUDID: ctx.Request.Header.Get("x-deviceuuid"),
			Language:   language,
		}

		ctx.Set(`header`, header)
		ctx.Set(`lang`, header.Language)
		ctx.Set("x-trace-id", uuid.Must(uuid.NewV4()).String())

		ctx.Next()
	}
}

// UserAuthMiddleware
// @Description: 用户登录鉴权
// @return gin.HandlerFunc
func UserAuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {

		token := request.NewHeaderManager(ctx).Token

		if token == `` {
			userTokenAuthFail(ctx)
			return
		}

		jwtSalt := config.String("token_jwt_salt.mapp", "")
		userId, _, _ := service.NewUserAuthService(ctx, global.DB).AuthJwtValid(token, jwtSalt)

		// 校验token
		tokenCache := cache.NewUserTokenCache(ctx)
		validToken := tokenCache.GetToken(userId, cache.UserTokenTypeApp)
		if validToken != token {
			userTokenAuthFail(ctx)
			return
		}

		if err := tokenCache.RefreshTokenTTL(userId, cache.UserTokenTypeApp); err != nil {
			userTokenAuthFail(ctx)
			return
		}

		userInfo, err := service.NewUserService(ctx, global.DB).GetUserById(userId)
		if err != nil {
			userTokenAuthFail(ctx, err.Error())
			return
		}

		if userInfo.Status == model.UserStatusDeactivate {
			userTokenAuthFail(ctx, `账号已注销`)
			return
		}

		if userInfo.Status == model.UserStatusBan {
			userTokenAuthFail(ctx, `账号已禁用`)
			return
		}

		ctx.Set(`user_id`, userId)
		ctx.Set(`user_info`, userInfo)
		ctx.Next()
	}
}
