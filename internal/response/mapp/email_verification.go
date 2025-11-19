package mapp

// SendVerifyCodeResp 发送验证码响应
type SendVerifyCodeResp struct {
	Message   string `json:"message"`             // 提示信息
	Email     string `json:"email,omitempty"`     // 邮箱地址
	ThirdUID  string `json:"third_uid,omitempty"` // 第三方UID（微信等）
}

// VerifyCodeResp 验证验证码响应
type VerifyCodeResp struct {
	Token  string `json:"token"`   // JWT Token
	UserId int    `json:"user_id"` // 用户ID
}

// LoginWay 登录方式信息
type LoginWay struct {
	LoginType int    `json:"login_type"` // 登录类型 1.小程序 2.微信服务号 3.apple 4.google 5.line 6.email
	LoginName string `json:"login_name"` // 登录名（邮箱、第三方名称等）
}

// GetLoginWaysResp 获取用户登录方式列表响应
type GetLoginWaysResp struct {
	LoginWays []LoginWay `json:"login_ways"` // 用户绑定的登录方式列表
}
