package manage

// RegisterReq 注册请求结构体
type RegisterReq struct {
	UserName string `json:"user_name" binding:"required"` // 用户名
	Password string `json:"password" binding:"required"`  // 密码
}
