package mapp

// BindWeChatReq 微信绑定请求
type BindWeChatReq struct {
	Code      string `json:"code" validate:"required" message:"required:微信授权码不能为空"`                                               // 微信授权码
	LoginType int    `json:"login_type" validate:"required|in:1,2" message:"required:登录类型不能为空|in:登录类型必须为1(小程序)或2(服务号)"` // 登录类型: 1=小程序, 2=服务号
	UserId    int    `json:"-"`                                                                                                          // 用户ID
}
