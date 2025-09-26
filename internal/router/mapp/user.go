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
	// userGroup.GET(`sign_uped_activity_ids`, mapp.GetUserSignUpedActivityIds)
	userGroup.GET(`job_config`, mapp.GetAllJobConfig)
}
