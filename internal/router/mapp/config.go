package mapp

import (
	"ohayo/internal/api/mapp"

	"github.com/gin-gonic/gin"
)

// @Title:
// @Author: yu lin zhong
// @Date: 2024/11/63 16:40
func ConfigRouter(group *gin.RouterGroup) {
	configGroup := group.Group(`config`)
	configGroup.GET(`js_sdk_ticket`, mapp.GetJSSdkTicket) // 旧接口：只返回ticket，前端自行签名
	configGroup.POST(`jssdk_config`, mapp.GetJSSdkConfig) // 新接口：返回完整配置，后端生成签名
	configGroup.POST(`location_info`, mapp.GetLocationInfo)
	configGroup.GET(`tag_list`, mapp.GetTagList)
}
