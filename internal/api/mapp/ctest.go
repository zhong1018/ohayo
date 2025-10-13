package mapp

import (
	"ohayo/pkg/env"
	"ohayo/pkg/utils"
	"ohayo/pkg/wslogger"
	"path/filepath"
	"strings"

	"gorm.io/gorm"

	cache "ohayo/internal/cache/common"
	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	"ohayo/internal/logic/mapp/ctest"
	"ohayo/internal/logic/mapp/user"
	requestBase "ohayo/internal/request"
	request "ohayo/internal/request/mapp"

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
	if env.IsTest(global.Env) {
		resp.FailWithMessage(ctx, "环境错误 此接口为临时接口")
		return
	}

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

// 上传本地文件到r2
// @Summary 上传文件到R2存储
// @Description 通过multipart/form-data格式上传文件到Cloudflare R2存储
// @Tags Ctest
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "上传的文件"
// @Param upload_scene formData string true "上传场景 1.用户个人信息图片 2.活动banner 3.职业配置icon"
// @Success 200 {object} resp.Response{data=string} "成功，返回HTTP状态码"
// @Failure 400 {object} resp.Response "请求错误"
// @Failure 500 {object} resp.Response "服务器内部错误"
// @Router /ctest/upload_file_to_r2 [post]
func UploadFileToR2(ctx *gin.Context) {
	req := request.UploadFileToR2{}
	if err := requestBase.ShouldBindForm(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	// 获取上传的文件
	file, fileHeader, err := ctx.Request.FormFile("file")
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	defer file.Close()

	fileExt := strings.TrimPrefix(filepath.Ext(fileHeader.Filename), ".") // 设置内容类型

	statusCode, err := ctest.NewCTestLogic(ctx, global.DB).UploadFileToR2(file, fileExt, req.UploadScene)
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	resp.OkWithData(ctx, statusCode)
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
		ctestLogic.SignUpAfterPay(req.ActivityId, req.UserId)
		if ctestLogic.HasError() {
			return ctestLogic.Error
		}

		resp.Ok(ctx)

		return nil
	})

	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
	}
}
