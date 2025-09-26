package mapp

import (
	"ohayo/internal/api/mapp"

	"github.com/gin-gonic/gin"
)

// @Title:
// @Author: yu lin zhong
// @Date: 2024/11/63 16:40

func CallbackRouter(group *gin.RouterGroup) {
	callbackGroup := group.Group(`callback`)

	callbackGroup.GET(`wechat_pay`, mapp.WeChatPayCallback)
}
