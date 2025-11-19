package mapp

import (
	"ohayo/internal/common/consts"
	"ohayo/internal/model"

	"github.com/gin-gonic/gin"
)

/**
@Description:
@Author: MingQun Zhang
@Date: 2022/11/21
**/

// HeaderManager
// @Description:
type HeaderManager struct {
	Token      string `json:"x-token"` // 用户登录凭证(非必填)
	Ip         string `json:"ip"`
	IpCountry  string `json:"cf-ipcountry"`
	UserAgent  string `json:"user-agent"`
	Time       int    `json:"time"`
	DeviceUDID string `json:"x-deviceuuid"` // 设备唯一标识
	Language   int    `json:"x-language"`   // 设备语言 默认简体中文 1简体中文 2繁体中文 3日文
	ClientType int    `json:"client_type"`  // 客户端类型
}

func NewHeaderManager(ctx *gin.Context) *HeaderManager {
	h, ok := ctx.Get(`header`)
	if !ok {
		return &HeaderManager{}
	}

	headerM, _ := h.(HeaderManager)

	return &headerM
}

func GetUserId(ctx *gin.Context) int {
	userId, ok := ctx.Get("user_id")
	if !ok {
		return 0
	}

	return userId.(int)
}

// GetUserInfo
//
//	@Description: 获取用户信息
//	@since 2024-09-27 16:16:57
func GetUserInfo(ctx *gin.Context) *model.User {
	userInfo, ok := ctx.Get("user_info")
	if !ok {
		userId := GetUserId(ctx)
		return &model.User{ID: userId}
	}

	return userInfo.(*model.User)
}

// GetLanguage
// @Description: 获取语言
// @since 2025-06-27 11:43:36
func GetLanguage(ctx *gin.Context) int {
	lang := ctx.GetInt(`lang`)
	if lang == 0 {
		lang = consts.I18nLanguageZhCn
	}

	return lang
}
