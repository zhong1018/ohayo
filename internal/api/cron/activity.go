package cron

import (
	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	logic "ohayo/internal/logic/cron/activity"

	"github.com/gin-gonic/gin"
)

// ChangeActivitySignInEnd godoc
// @Summary 变更活动报名结束时间
// @Description 变更活动报名结束时间接口
// @Tags 活动
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response{data=cron.ChangeActivitySignInEndResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /activity/change_sign_in_end [post]
// @since 2024-06-20 15:46:55
func ChangeActivitySignInEnd(ctx *gin.Context) {
	l := logic.NewActivityLogic(ctx, global.DB)
	res := l.ChangeActivitySignInEnd()
	if l.HasError() {
		resp.FailWithMessage(ctx, l.Error.Error())
		return
	}

	resp.OkWithData(ctx, res)
}
