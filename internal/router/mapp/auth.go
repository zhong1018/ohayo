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
	{
		// 普通登录
		authGroup.POST(`login`, mapp.Login)

		// 邮箱验证码登录
		emailGroup := authGroup.Group(`email`)
		{
			emailGroup.POST(`send_login_code`, mapp.SendLoginVerifyCode)
			emailGroup.POST(`verify_login_code`, mapp.VerifyLoginCode)
		}
	}
}
