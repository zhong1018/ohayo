package mapp

import (
	"ohayo/internal/api/mapp"

	"github.com/gin-gonic/gin"
)

// @Title:
// @Author: yu lin zhong
// @Date: 2024/11/63 16:40

// PublicActivityRouter 公开的活动接口（无需认证）
func PublicActivityRouter(group *gin.RouterGroup) {
	activityGroup := group.Group(`activity`)
	// 公开接口：未登录用户也可以访问
	activityGroup.POST(`public_list`, mapp.PublicListActivity)
	activityGroup.POST(`public_detail`, mapp.PublicDetailActivity)
}

// ActivityRouter 需要认证的活动接口
func ActivityRouter(group *gin.RouterGroup) {
	activityGroup := group.Group(`activity`)
	// 需要登录的活动列表和详情
	activityGroup.POST(`list`, mapp.ListActivity)
	activityGroup.POST(`detail`, mapp.DetailActivity)
	// activityGroup.POST(`sign_up`, mapp.SignUpActivity)
	activityGroup.POST(`sign_up_offline`, mapp.SignUpActivityOffline)
	activityGroup.GET(`sign_up_info`, mapp.AvtivitySignUpInfo)
	activityGroup.POST(`view_user_profile`, mapp.ViewActivityUserProfile)

	activityGroup.POST(`:id/scan/notify`, mapp.ActivityScanNotify)
}
