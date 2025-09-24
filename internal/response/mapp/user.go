package mapp

type LoginResp struct {
	UserId          int    `json:"user_id"`           // 用户id
	Token           string `json:"token"`             // 用户token
	Name            string `json:"name"`              // 从第三方获得的name
	IsNew           bool   `json:"is_new"`            // 是否是新用户
	IsSubmitProfile int    `json:"is_submit_profile"` // 是否已经上传过个人资料 1.是 2.否
	CreateTime      int    `json:"create_time"`       // 创建时间
}
