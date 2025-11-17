package mapp

import (
	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	logic "ohayo/internal/logic/mapp/banner"
	requestBase "ohayo/internal/request"
	request "ohayo/internal/request/mapp"
	response "ohayo/internal/response/mapp"

	"github.com/gin-gonic/gin"
)

// ListBanner godoc
// @Summary 横幅列表
// @Description 横幅列表接口
// @Tags 横幅
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response{data=response.ListBannerResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /banner/list [get]
// @since 2024-11-17 16:00:00
func ListBanner(ctx *gin.Context) {
	bannerList, err := logic.NewBannerLogic(ctx, global.DB).ListBanner()
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	resp.OkWithData(ctx, response.ListBannerResp{
		List: bannerList,
	})
}

// DetailBanner godoc
// @Summary 横幅详情
// @Description 横幅详情接口
// @Tags 横幅
// @Accept json
// @Produce json
// @Param banner_id query int true "横幅ID"
// @Success 200 {object} resp.Response{data=response.DetailBannerResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /banner/detail [get]
// @since 2024-11-17 16:00:00
func DetailBanner(ctx *gin.Context) {
	var req request.DetailBannerReq
	if err := requestBase.ShouldBindQuery(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	banner, err := logic.NewBannerLogic(ctx, global.DB).DetailBanner(req.BannerId)
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	resp.OkWithData(ctx, response.DetailBannerResp{
		Item: banner,
	})
}
