package mapp

import (
	"ohayo/internal/api/mapp"

	"github.com/gin-gonic/gin"
)

// @Title:
// @Author: yu lin zhong
// @Date: 2024/11/63 16:40

func ActivityRouter(group *gin.RouterGroup) {
	activityGroup := group.Group(`activity`)
	activityGroup.POST(`list`, mapp.ListActivity)
	activityGroup.POST(`detail`, mapp.DetailActivity)
	// activityGroup.POST(`sign_up`, mapp.SignUpActivity)
	activityGroup.POST(`sign_up_offline`, mapp.SignUpActivityOffline)
	activityGroup.GET(`sign_up_info`, mapp.AvtivitySignUpInfo)
	activityGroup.POST(`view_user_profile`, mapp.ViewActivityUserProfile)

	activityGroup.POST(`:id/scan/notify`, mapp.ActivityScanNotify)
}
