package cron

import (
	"ohayo/internal/api/cron"

	"github.com/gin-gonic/gin"
)

// @Title:
// @Author: yu lin zhong
// @Date: 2024/11/63 16:40

func ActivityRouter(group *gin.RouterGroup) {
	activityGroup := group.Group(`activity`)
	activityGroup.POST(`change_sign_in_end`, cron.ChangeActivitySignInEnd)
}
