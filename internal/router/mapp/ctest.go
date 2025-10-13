package mapp

import (
	"ohayo/internal/api/mapp"
	"ohayo/internal/common/middleware"

	"github.com/gin-gonic/gin"
)

// @Title:
// @Author: yu lin zhong
// @Date: 2024/11/63 16:40

func CTestRouter(group *gin.RouterGroup) {
	ctestGroup := group.Group(`ctest`).Use(middleware.CTestLoginMiddleware())
	ctestGroup.POST(`login`, mapp.CTestLogin)
	// 授权相关 后面加
	ctestGroup.GET(`get_oauth_url`, mapp.GetOAuthUrl)
	ctestGroup.POST(`upload_file_to_r2`, mapp.UploadFileToR2)
	ctestGroup.POST(`sign_up_after_pay`, mapp.CtestSignUpAfterPay)
}
