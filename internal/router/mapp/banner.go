package mapp

import (
	"ohayo/internal/api/mapp"

	"github.com/gin-gonic/gin"
)

// @Title:
// @Author: yu lin zhong
// @Date: 2024/11/63 16:40

func BannerRouter(group *gin.RouterGroup) {
	bannerGroup := group.Group(`banner`)
	bannerGroup.GET(`list`, mapp.ListBanner)
	bannerGroup.GET(`detail`, mapp.DetailBanner)
}
