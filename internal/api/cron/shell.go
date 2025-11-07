package cron

import (
	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	logic "ohayo/internal/logic/mapp/common"

	"github.com/gin-gonic/gin"
)

// InitLocationAbbr
// @Summary 初始化位置缩写
// @Description 初始化位置缩写
// @Tags 配置-无需鉴权
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response "成功"
// @Failure 400 {object} resp.Response "失败"
// @Router /config/init_location_abbr [post]
// @since 2025-06-03 11:03:34
func InitLocationAbbr(ctx *gin.Context) {
	l := logic.NewCommonLogic(ctx, global.DB)
	err := l.InitLocationAbbr()
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	resp.Ok(ctx)
}
