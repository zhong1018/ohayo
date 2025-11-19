package mapp

// SendLoginVerifyCodeReq 发送登录验证码请求
type SendLoginVerifyCodeReq struct {
	Email string `json:"email" validate:"required|email" message:"required:邮箱不能为空|email:邮箱格式错误"`
}

// VerifyLoginCodeReq 验证登录验证码请求
type VerifyLoginCodeReq struct {
	Email string `json:"email" validate:"required|email" message:"required:邮箱不能为空|email:邮箱格式错误"`
	Code  string `json:"code" validate:"required|regex:^[0-9]{4}$" message:"required:验证码不能为空|regex:验证码为4位数字"`
}

// SendAccountVerifyCodeReq 发送账户验证码请求（统一接口：绑定/解绑）
type SendAccountVerifyCodeReq struct {
	Email     string `json:"email" validate:"required|email" message:"required:邮箱不能为空|email:邮箱格式错误"`
	Operation string `json:"operation" validate:"required|in:bind,unbind" message:"required:操作类型不能为空|in:操作类型必须为bind或unbind"` // bind: 绑定, unbind: 解绑
}

// VerifyAccountCodeReq 验证账户验证码请求（统一接口：绑定/解绑）
type VerifyAccountCodeReq struct {
	Email     string `json:"email" validate:"required|email" message:"required:邮箱不能为空|email:邮箱格式错误"`
	Code      string `json:"code" validate:"required|regex:^[0-9]{4}$" message:"required:验证码不能为空|regex:验证码为4位数字"`
	Operation string `json:"operation" validate:"required|in:bind,unbind" message:"required:操作类型不能为空|in:操作类型必须为bind或unbind"` // bind: 绑定, unbind: 解绑
	UserId    int    `json:"-"` // 用户ID
}
