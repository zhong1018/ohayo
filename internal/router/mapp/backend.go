package mapp

import (
	"ohayo/internal/api/mapp"
	"ohayo/internal/common/middleware"

	"github.com/gin-gonic/gin"
)

// @Title:
// @Author: yu lin zhong
// @Date: 2024/11/63 16:40

func BackendRouter(group *gin.RouterGroup) {
	backendGroup := group.Group(`backend`).Use(middleware.BackendMiddleware())
	backendGroup.POST(`init_fake_user`, mapp.InitFakeUser)
	backendGroup.POST(`fake_sign_up_activity`, mapp.FakerSignUpActivity)
	backendGroup.POST(`upload_file_to_r2`, mapp.UploadFileToR2)
	backendGroup.POST(`init_tag_list`, mapp.InitTagList)
}
