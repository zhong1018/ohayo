package manage

import (
	"ohayo/internal/api/manage"

	"github.com/gin-gonic/gin"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2024/5/23 16:40

func AuthRouter(group *gin.RouterGroup) {
	group.POST(`login`, manage.Login)
	group.POST(`register`, manage.Register)
}
