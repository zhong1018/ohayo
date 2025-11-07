package cron

import (
	"ohayo/internal/api/cron"

	"github.com/gin-gonic/gin"
)

func ShellRouter(group *gin.RouterGroup) {
	shellGroup := group.Group(`shell`)
	shellGroup.GET(`init_location_abbr`, cron.InitLocationAbbr)
}
