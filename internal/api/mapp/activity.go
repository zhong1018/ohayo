package mapp

import (
	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	logic "ohayo/internal/logic/mapp/activity"
	requestBase "ohayo/internal/request"
	request "ohayo/internal/request/mapp"
	response "ohayo/internal/response/mapp"

	"github.com/gin-gonic/gin"
)

// ListActivity godoc
// @Summary 活动列表
// @Description 活动列表接口
// @Tags 活动
// @Accept json
// @Produce json
// @Param data body request.ListActivityReq true "活动列表请求参数"
// @Success 200 {object} resp.Response{data=response.ListActivityResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /activity/list [post]
// @since 2024-06-20 15:46:55
func ListActivity(ctx *gin.Context) {
	var req request.ListActivityReq
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	activityList, err := logic.NewActivityLogic(ctx, global.DB).ListActivity(&req)
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	resp.OkWithData(ctx, response.ListActivityResp{
		List: activityList,
	})
}
