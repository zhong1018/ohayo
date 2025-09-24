package mapp

import (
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
// @Router /manage/common/upload-presigned-url [post]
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
