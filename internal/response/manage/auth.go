package manage

// RegisterResp 注册响应结构体
type RegisterResp struct {
	Token        string `json:"token"`        // JWT令牌
	Id           int    `json:"id"`           // 管理员ID
	IsSuperAdmin bool   `json:"isSuperAdmin"` // 是否超级管理员
}
