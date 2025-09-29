package manage

import (
	"github.com/gin-gonic/gin"
)

// HeaderManager
// @Description:
type HeaderManager struct {
	Token     string `json:"x-token"` // 用户登录凭证(非必填)
	Ip        string `json:"ip"`
	IpCountry string `json:"cf-ipcountry"`
	UserAgent string `json:"user-agent"`
	Time      int    `json:"time"`
	RequestId string `json:"request_id"`
}

func NewHeaderManager(ctx *gin.Context) *HeaderManager {
	h, ok := ctx.Get(`header`)
	if !ok {
		return &HeaderManager{}
	}

	headerM, _ := h.(HeaderManager)

	return &headerM
}

// GetAdminId
// @Description: 获取admin_id
// @since 2025-03-14 17:19:59
func GetAdminId(ctx *gin.Context) int {
	adminId, ok := ctx.Get("admin_id")
	if !ok {
		return 0
	}

	return adminId.(int)
}

// GetAdminName
// @Description: 获取 admin_name
// @since 2025-04-10 16:04:04
func GetAdminName(ctx *gin.Context) string {
	adminName, ok := ctx.Get("admin_name")
	if !ok {
		return ""
	}

	return adminName.(string)
}
