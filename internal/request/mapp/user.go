package mapp

// LoginReq
// @Description: 用户登录
// @since 2024-09-12 18:44:28
type LoginReq struct {
	LoginType int    `json:"login_type" validate:"required" message:"required:登录方式不能为空"` // 登录方式 1:微信小程序登录 2:微信服务号登录
	WxCode    string `json:"wx_code" validate:"required" message:"required:微信服务号授权码不能为空"` // 微信服务号授权码
}
