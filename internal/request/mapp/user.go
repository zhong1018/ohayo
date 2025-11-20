package mapp

// LoginReq
// @Description: 用户登录（支持多种登录方式）
// @since 2024-09-12 18:44:28
type LoginReq struct {
	LoginType int    `json:"login_type" validate:"required" message:"required:登录方式不能为空"` // 登录类型 1.小程序 2.微信服务号 3.apple 4.google 5.line 6.email
	Username  string `json:"username"`                                                   // 用户名（邮箱/手机号等，login_type=6时必填）
	Code      string `json:"code"`                                                       // 验证码或授权码（微信code、邮箱验证码等）
	WxCode    string `json:"wx_code"`                                                    // 微信授权码（兼容旧版本，优先使用code字段）
}
