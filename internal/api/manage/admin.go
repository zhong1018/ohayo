package manage

import (
	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	"ohayo/internal/logic/manage/admin"
	"ohayo/internal/request/manage"

	"github.com/gin-gonic/gin"
)

// AdminInfo
// @Summary 获取管理员信息
// @Description 获取当前登录管理员的详细信息
// @Tags 管理员
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} resp.Response{data=manage.AdminInfoResp} "成功"
// @Failure 400 {object} resp.Response "失败"
// @Router /manage/admin/info [get]
// @since 2024-11-28 21:57:16
func AdminInfo(ctx *gin.Context) {
	adminLogic := admin.NewAdminLogic(ctx, global.DB)
	ret := adminLogic.GetAdminInfo(manage.GetAdminId(ctx))
	if adminLogic.HasError() {
		resp.FailWithMessage(ctx, adminLogic.Error.Error())
		return
	}

	resp.OkWithData(ctx, ret)
}
