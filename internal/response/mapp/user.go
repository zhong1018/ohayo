package mapp

type JobConfigResp struct {
	ID    int    `json:"id"`    // 主键ID
	Name  string `json:"name"`  // 职业名称
	Icon  string `json:"icon"`  // 图标
	Sort  int    `json:"sort"`  // 排序
}

type LoginResp struct {
	UserId          int    `json:"user_id"`           // 用户id
	Token           string `json:"token"`             // 用户token
}

type UserInfoResp struct {
	UserId          int    `json:"user_id"`           // 用户id
	Status          int    `json:"status"`            // 用户状态 1.正常 2.禁用 3.注销
	DeactivateTime  int    `json:"deactivate_time"`   // 预计注销时间
	Name            string `json:"name"`              // 从第三方获得的name
	IsSubmitProfile int    `json:"is_submit_profile"` // 是否已经上传过个人资料 1.是 2.否
	SubmitType      int    `json:"submit_type"`       // 提交类型 1.未填写资料 2.填写过资料（未完整）3.填写过资料（完整）
	CreateTime      int    `json:"create_time"`       // 创建时间
}
