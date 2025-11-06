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
	configGroup.GET(`js_sdk_ticket`, mapp.GetJSSdkTicket)
	configGroup.POST(`location_info`, mapp.GetLocationInfo)
	configGroup.GET(`tag_list`, mapp.GetTagList)
}

