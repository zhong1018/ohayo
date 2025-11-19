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

	// 账户相关接口（邮箱绑定/解绑）
	accountGroup := userGroup.Group(`account`)
	{
		// 获取用户绑定的登录方式列表
		accountGroup.GET(`login_way`, mapp.GetLoginWays)

		// 邮箱绑定/解绑接口
		accountGroup.POST(`send_verify_code`, mapp.SendAccountVerifyCode)
		accountGroup.POST(`verify_code`, mapp.VerifyAccountCode)

		// 微信绑定/解绑接口
		wechatGroup := accountGroup.Group(`wechat`)
		{
			wechatGroup.POST(`send_verify_code`, mapp.SendWeChatVerifyCode)
			wechatGroup.POST(`verify_code`, mapp.VerifyWeChatCode)
		}
	}
}
