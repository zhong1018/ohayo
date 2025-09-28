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
// @Summary 上传本地文件到r2
// @Description 上传本地文件到r2
// @Tags Ctest
// @Accept json
// @Produce json
// @Param data body request.UploadLocalFileToR2Req true "上传本地文件到r2请求参数"
// @Success 200 {object} resp.Response{data=int} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /ctest/upload_file_to_r2 [post]
func UploadFileToR2(ctx *gin.Context) {
	req := request.UploadFileToR2{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	// 获取上传的文件
	file, fileHeader, err := ctx.Request.FormFile("file")
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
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
