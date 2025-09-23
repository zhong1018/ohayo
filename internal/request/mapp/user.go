package mapp

// LoginReq
// @Description: 用户登录
// @since 2024-09-12 18:44:28
type LoginReq struct {
	LoginType int    `json:"login_type" validate:"required" message:"required:登录方式不能为空"` // 登录方式
	WxCode    string `json:"wx_code"`                                                    // 微信服务号授权码
}
