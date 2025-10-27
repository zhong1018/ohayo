package mapp

import (
	"ohayo/pkg/utils"
	"ohayo/pkg/wslogger"

	"gorm.io/gorm"

	cache "ohayo/internal/cache/common"
	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	"ohayo/internal/logic/mapp/ctest"
	"ohayo/internal/logic/mapp/user"
	requestBase "ohayo/internal/request"
	request "ohayo/internal/request/mapp"
	"ohayo/internal/service"

	"github.com/gin-gonic/gin"
)

// Login godoc
// @Summary ctest登录
// @Description ctest登录接口
// @Tags Ctest
// @Accept json
// @Produce json
// @Param data body request.LoginReq true "登录请求参数"
// @Success 200 {object} resp.Response{data=mapp.LoginResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /ctest/login [post]
// @since 2024-06-20 15:46:55
func CTestLogin(ctx *gin.Context) {
	req := request.LoginReq{}
	if err := requestBase.ShouldBindForm(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	headerReq, _ := ctx.Value("header").(request.HeaderManager)

	// 加锁防止并发提交
	cache.NewUserTokenCache(ctx).GetUserLoginLock(headerReq.DeviceUDID)
	defer cache.NewUserTokenCache(ctx).DelUserLoginLock(headerReq.DeviceUDID)

	// 开启事务
	err := global.DB.Transaction(func(tx *gorm.DB) error {
		ctestAuth := ctest.NewCTestLogic(ctx, tx)
		loginResp := ctestAuth.CTestLogin(headerReq, req)
		if ctestAuth.HasError() {
			return ctestAuth.Error
		}

		wslogger.Custom("api_user_login", utils.JSONEncode(gin.H{"user_id": loginResp.UserId, "header": headerReq}))

		resp.OkWithData(ctx, loginResp)

		return nil
	})

	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
	}
}

// 获取链接
// @Summary 获取链接
// @Description 获取链接
// @Tags Ctest
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response{data=string} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /ctest/get_oauth_url [get]
func GetOAuthUrl(ctx *gin.Context) {
	url := user.NewAuthLogic(ctx, global.DB).GetOAuthUrl()

	resp.OkWithData(ctx, url)
}

// SignUpAfterPay
// @Summary 报名活动(支付完成)
// @Description 报名活动(支付完成)
// @Tags Ctest
// @Accept json
// @Produce json
// @Param data body request.SignUpAfterPayReq true "报名活动(支付完成)请求参数"
// @Success 200 {object} resp.Response{data=string} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /ctest/sign_up_after_pay [post]
func CtestSignUpAfterPay(ctx *gin.Context) {
	req := request.SignUpAfterPayReq{}
	if err := requestBase.ShouldBindForm(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	// 加锁防止并发提交
	cache.NewUserSignUpCacheCache(ctx).GetUserSignUpLock(req.ActivityId)
	defer cache.NewUserSignUpCacheCache(ctx).DelUserSignUpLock(req.ActivityId)

	// 开启事务
	err := global.DB.Transaction(func(tx *gorm.DB) error {
		ctestLogic := ctest.NewCTestLogic(ctx, tx)
		err := ctestLogic.SignUpAfterPay(req.ActivityId, req.UserId)
		if err != nil {
			return err
		}

		resp.Ok(ctx)

		return nil
	})

	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
	}
}

// InitFromXML godoc
// @Summary 初始化位置信息
// @Description 从XML文件初始化位置信息
// @Tags Ctest
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /ctest/init_location [get]
func InitFromXML(ctx *gin.Context) {
	locationInitService := service.NewLocationInitService(global.DB)
	err := locationInitService.InitFromXML(ctx, "cn_loclist.xml")
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	resp.Ok(ctx)
}
