package mapp

import (
	"ohayo/internal/api/mapp"

	"github.com/gin-gonic/gin"
)

// @Title:
// @Author: yu lin zhong
// @Date: 2024/11/63 16:40

func UserRouter(group *gin.RouterGroup) {
	userGroup := group.Group(`user`)
	userGroup.POST(`logout`, mapp.Logout)
	userGroup.POST(`submit_profile`, mapp.SubmitUserProfile)
	userGroup.POST(`update_profile`, mapp.UpdateUserProfile)
	userGroup.GET(`get_user_profile`, mapp.GetUserProfile)
	userGroup.GET(`job_config`, mapp.GetAllJobConfig)
	userGroup.GET(`deactivate`, mapp.DeactivateUser)
	userGroup.GET(`undeactivate`, mapp.UnDeactivateUser)
	userGroup.GET(`info`, mapp.UserInfo)
	userGroup.POST(`activity`, mapp.MyActivityList)

	// 账户相关接口
	accountGroup := userGroup.Group(`account`)
	{
		// 获取用户绑定的登录方式列表
		accountGroup.GET(`login_way`, mapp.GetLoginWays)

		// 统一解绑接口（邮箱/微信等）
		accountGroup.POST(`unbind`, mapp.UnbindAccount)

		// 邮箱绑定接口
		emailGroup := accountGroup.Group(`email`)
		{
			emailGroup.POST(`send_bind_code`, mapp.SendBindVerifyCode)
			emailGroup.POST(`bind`, mapp.BindEmail)
		}

		// 微信绑定接口
		wechatGroup := accountGroup.Group(`wechat`)
		{
			wechatGroup.POST(`bind`, mapp.BindWeChat)
		}
	}
}
