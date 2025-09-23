package mapp

import (
	"fmt"
	"ohayo/pkg/utils"
	"ohayo/pkg/wslogger"

	"gorm.io/gorm"

	cache "ohayo/internal/cache/common"
	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	"ohayo/internal/logic/mapp/user"
	requestBase "ohayo/internal/request"
	request "ohayo/internal/request/mapp"

	"github.com/gin-gonic/gin"
)

// Login godoc
// @Summary 用户登录
// @Description 用户登录接口
// @Tags 用户认证
// @Accept json
// @Produce json
// @Param data body request.LoginReq true "登录请求参数"
// @Success 200 {object} resp.Response{data=mapp.LoginResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /auth/login [post]
// @since 2024-06-20 15:46:55
func Login(ctx *gin.Context) {
	req := request.LoginReq{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	headerReq, _ := ctx.Value("header").(request.HeaderManager)

	// 加锁防止并发提交
	cache.NewUserTokenCache(ctx).GetUserLoginLock(headerReq.DeviceUDID)
	defer cache.NewUserTokenCache(ctx).DelUserLoginLock(headerReq.DeviceUDID)

	// 开启事务
	err := global.DB.Transaction(func(tx *gorm.DB) error {
		userAuth := user.NewAuthLogic(ctx, tx)
		loginResp := userAuth.Login(headerReq, req)
		if userAuth.HasError() {
			return userAuth.Error
		}

		wslogger.Custom("api_user_login", utils.JSONEncode(gin.H{"user_id": loginResp.UserId, "header": headerReq}))

		resp.OkWithData(ctx, loginResp)

		return nil
	})

	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
	}
}

// Logout godoc
// @Summary 退出登录
// @Description 退出登录接口
// @Tags 用户认证
// @Accept json
// @Produce json
// @Param Authorization header string true "用户令牌"
// @Success 200 {object} resp.Response "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /auth/logout [post]
// @since 2024-06-20 15:46:48
func Logout(ctx *gin.Context) {
	user.NewAuthLogic(ctx, global.DB).Logout(request.GetUserId(ctx))

	resp.Ok(ctx)
}

// 获取链接
func GetOAuthUrl(ctx *gin.Context) {
	url := user.NewAuthLogic(ctx, global.DB).GetOAuthUrl()

	resp.OkWithData(ctx, url)
}

func GetCode(ctx *gin.Context) {
	fmt.Println("GetCode", ctx.Query("code"))
	resp.Ok(ctx)
}
