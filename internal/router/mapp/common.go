package mapp

import (
	"ohayo/internal/api/mapp"

	"github.com/gin-gonic/gin"
)

// @Title:
// @Author: yu lin zhong
// @Date: 2024/11/63 16:40

func CommonRouter(group *gin.RouterGroup) {
	userGroup := group.Group(`common`)
	userGroup.POST(`upload_presigned_url`, mapp.UploadPresignedUrl)
	userGroup.GET(`js_sdk_ticket`, mapp.GetJSSdkTicket)
}

