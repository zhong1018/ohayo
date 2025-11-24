package mapp

import (
	cache "ohayo/internal/cache/common"
	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	logic "ohayo/internal/logic/mapp/common"
	requestBase "ohayo/internal/request"
	request "ohayo/internal/request/mapp"
	response "ohayo/internal/response/mapp"

	"github.com/gin-gonic/gin"
)

// UploadPresignedUrl
// @Summary 生成上传预签名URL
// @Description 生成r2预签名url，用于文件上传
// @Tags 通用
// @Accept json
// @Produce json
// @Param request body request.UploadPresignedUrlRequest true "预签名URL请求参数"
// @Success 200 {object} resp.Response{data=response.UploadPresignedUrlResponse} "成功"
// @Failure 400 {object} resp.Response "失败"
// @Router /common/upload_presigned_url [post]
// @since 2025-06-03 11:03:34
func UploadPresignedUrl(ctx *gin.Context) {
	req := request.UploadPresignedUrlRequest{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	var res *response.UploadPresignedUrlResponse

	logic := logic.NewCommonLogic(ctx, global.DB)
	res = logic.UploadPresignedUrl(req)
	if logic.HasError() {
		resp.FailWithMessage(ctx, logic.Error.Error())
		return
	}

	resp.OkWithData(ctx, res)
}

// GetJSSdkTicket
// @Summary 获取JS-SDK票据
// @Description 获取JS-SDK票据（旧接口，前端自行生成签名）
// @Tags 配置-无需鉴权
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response{data=string} "成功"
// @Failure 400 {object} resp.Response "失败"
// @Router /config/js_sdk_ticket [get]
// @since 2025-06-03 11:03:34
func GetJSSdkTicket(ctx *gin.Context) {
	tokenCache := cache.NewWxTokenCache(ctx)

	ticket, err := tokenCache.GetJSSdkTicket()
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	resp.OkWithData(ctx, ticket)
}

// GetJSSdkConfig
// @Summary 获取JSSDK配置
// @Description 获取微信JSSDK配置（包含appId、timestamp、nonceStr、signature）- 后端生成签名
// @Tags 配置-无需鉴权
// @Accept json
// @Produce json
// @Param data body request.GetJSSdkConfigReq true "JSSDK配置请求参数"
// @Success 200 {object} resp.Response{data=response.GetJSSdkConfigResp} "成功"
// @Failure 400 {object} resp.Response "失败"
// @Router /config/jssdk_config [post]
// @since 2024-11-24
func GetJSSdkConfig(ctx *gin.Context) {
	req := request.GetJSSdkConfigReq{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	tokenCache := cache.NewWxTokenCache(ctx)

	config, err := tokenCache.GenerateJSSdkConfig(req.URL)
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	response := response.GetJSSdkConfigResp{
		AppID:     config.AppID,
		Timestamp: config.Timestamp,
		NonceStr:  config.NonceStr,
		Signature: config.Signature,
	}

	resp.OkWithData(ctx, response)
}

// GetLocationInfo
// @Summary 获取位置信息
// @Description 获取位置信息
// @Tags 配置-无需鉴权
// @Accept json
// @Produce json
// @Param request body request.LocationInfoReq true "位置信息请求参数"
// @Success 200 {object} resp.Response{data=response.LocationInfoResp} "成功"
// @Failure 400 {object} resp.Response "失败"
// @Router /config/location_info [post]
// @since 2025-06-03 11:03:34
func GetLocationInfo(ctx *gin.Context) {
	req := request.LocationInfoReq{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	var res *response.LocationInfoResp

	logic := logic.NewCommonLogic(ctx, global.DB)
	res = logic.GetLocationInfo(req.ParentID)
	if logic.HasError() {
		resp.FailWithMessage(ctx, logic.Error.Error())
		return
	}

	resp.OkWithData(ctx, res)
}

// GetTagList
// @Summary 获取标签列表
// @Description 获取标签列表（根据x-language请求头返回对应语言的标题，如果未设置则返回默认语言）
// @Tags 配置-无需鉴权
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response{data=response.TagConfigResp} "成功"
// @Failure 400 {object} resp.Response "失败"
// @Router /config/tag_list [get]
// @since 2025-06-03 11:03:34
func GetTagList(ctx *gin.Context) {
	// 获取请求头中的语言信息
	headerReq, _ := ctx.Value("header").(request.HeaderManager)
	language := headerReq.Language

	logic := logic.NewCommonLogic(ctx, global.DB)
	res := logic.GetTagListByLanguage(language)
	if logic.HasError() {
		resp.FailWithMessage(ctx, logic.Error.Error())
		return
	}

	resp.OkWithData(ctx, res)
}
