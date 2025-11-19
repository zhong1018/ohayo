package mapp

// SendWeChatVerifyCodeReq 发送微信验证码请求（绑定/解绑）
type SendWeChatVerifyCodeReq struct {
	Code      string `json:"code" validate:"required" message:"required:微信授权码不能为空"`                                               // 微信授权码
	LoginType int    `json:"login_type" validate:"required|in:1,2" message:"required:登录类型不能为空|in:登录类型必须为1(小程序)或2(服务号)"` // 登录类型: 1=小程序, 2=服务号
	Operation string `json:"operation" validate:"required|in:bind,unbind" message:"required:操作类型不能为空|in:操作类型必须为bind或unbind"`   // bind: 绑定, unbind: 解绑
	UserId    int    `json:"-"`                                                                                                          // 用户ID
}

// VerifyWeChatCodeReq 验证微信代码请求（绑定/解绑）
type VerifyWeChatCodeReq struct {
	Code      string `json:"code" validate:"required" message:"required:微信授权码不能为空"`                                               // 微信授权码
	LoginType int    `json:"login_type" validate:"required|in:1,2" message:"required:登录类型不能为空|in:登录类型必须为1(小程序)或2(服务号)"` // 登录类型: 1=小程序, 2=服务号
	Operation string `json:"operation" validate:"required|in:bind,unbind" message:"required:操作类型不能为空|in:操作类型必须为bind或unbind"`   // bind: 绑定, unbind: 解绑
	UserId    int    `json:"-"`                                                                                                          // 用户ID
}
