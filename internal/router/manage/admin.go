package manage

import (
	"ohayo/internal/api/manage"

	"github.com/gin-gonic/gin"
)

// AdminRouter
// @Description:
// @param group
// @since 2025-04-09 15:35:08
func AdminRouter(group *gin.RouterGroup) {
	authRouterGroup := group.Group(`admin`)
	{
		authRouterGroup.POST(`info`, manage.AdminInfo)
		authRouterGroup.POST(`logout`, manage.Logout)
	}
}
