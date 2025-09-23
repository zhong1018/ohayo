package mapp

import (
	"ohayo/internal/api/mapp"

	"github.com/gin-gonic/gin"
)

// @Title:
// @Author: yu lin zhong
// @Date: 2024/11/63 16:40

func AuthRouter(group *gin.RouterGroup) {
	group.POST(`login`, mapp.Login)
	group.POST(`logout`, mapp.Logout)
	group.POST(`get_oauth_url`, mapp.GetOAuthUrl)
	group.POST(`get_code`, mapp.GetCode)
}
