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
	"gorm.io/gorm"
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

		language, err := strconv.Atoi(ctx.Request.Header.Get("x-language"))
		if err != nil {
			// 默认使用繁体中文
			language = _const.I18nLanguageZhTw
		}

		from, err := strconv.Atoi(ctx.Request.Header.Get("x-from"))
		if err != nil {
			from = model.LoginTypeWxMiniApp
		}

		header := request.HeaderManager{
			Token:      ctx.Request.Header.Get(`x-token`),
			UserAgent:  ctx.Request.UserAgent(),
			Ip:         utils.IfCond(ctx.Request.Header.Get("True-Client-Ip") != "", ctx.Request.Header.Get("True-Client-Ip"), ctx.ClientIP()).(string),
			Time:       timer,
			IpCountry:  utils.IfCond(ctx.Request.Header.Get("cf-ipcountry") != "", ctx.Request.Header.Get("cf-ipcountry"), "ot").(string),
			Language:   language,
			DeviceUDID: ctx.Request.Header.Get("x-udid"),
		}

		ctx.Set(`header`, header)
		ctx.Set(`lang`, header.Language)
		ctx.Set(`from`, from)
		ctx.Set("x-trace-id", uuid.Must(uuid.NewV4()).String())

		ctx.Next()
	}
}

func GetFrom(ctx *gin.Context) int {
	from, ok := ctx.Get("from")
	if !ok {
		return 0
	}

	return from.(int)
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
		from := GetFrom(ctx)
		var jwtKey, tokenType string

		switch from {
		case model.LoginTypeWxWeb, model.LoginTypeEmail:
			jwtKey = "token_jwt_salt.wx_web"
			tokenType = cache.UserTokenTypeWxWeb
		case model.LoginTypeWxMiniApp:
			jwtKey = "token_jwt_salt.wx_mapp"
			tokenType = cache.UserTokenTypeMiniApp
		default:
			// 默认使用 web 的token配置（兼容其他登录方式）
			jwtKey = "token_jwt_salt.wx_web"
			tokenType = cache.UserTokenTypeWxWeb
		}

		jwtSalt := config.String(jwtKey, "")
		userId, _, _ := service.NewUserAuthService(ctx, global.DB).AuthJwtValid(token, jwtSalt)

		// 校验token
		tokenCache := cache.NewUserTokenCache(ctx)
		validToken := tokenCache.GetToken(userId, tokenType)
		if validToken != token {
			userTokenAuthFail(ctx)
			return
		}

		if err := tokenCache.RefreshTokenTTL(userId, tokenType); err != nil {
			userTokenAuthFail(ctx)
			return
		}

		userInfo, err := service.NewUserService(ctx, global.DB).GetUserById(userId)
		if err != nil {
			userTokenAuthFail(ctx, err.Error())
			return
		}

		if userInfo.DeactivateTime != 0 && userInfo.DeactivateTime <= utils.UnixTs() {
			_ = tokenCache.DeleteToken(userId, tokenType)
			err = global.DB.Transaction(func(tx *gorm.DB) error {
				return service.NewUserService(ctx, tx).MakeUserDeactivate(userId)
			})
			if err != nil {
				userTokenAuthFail(ctx, err.Error())
				return
			}
			userTokenAuthFail(ctx)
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
