package mapp

import (
	"ohayo/internal/api/mapp"

	"github.com/gin-gonic/gin"
)

// @Title:
// @Author: yu lin zhong
// @Date: 2024/11/63 16:40

func AuthRouter(group *gin.RouterGroup) {
	authGroup := group.Group(`auth`)

	authGroup.POST(`login`, mapp.Login)
}
