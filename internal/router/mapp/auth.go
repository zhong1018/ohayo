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
		// 统一登录接口（支持微信、邮箱验证码等多种登录方式）
		authGroup.POST(`login`, mapp.Login)

		// 邮箱验证码相关
		emailGroup := authGroup.Group(`email`)
		{
			emailGroup.POST(`send_login_code`, mapp.SendLoginVerifyCode)
		}
	}
}
