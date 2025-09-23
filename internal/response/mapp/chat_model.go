package mapp

// ChatModelItemResp AI角色聊天模型
type AiCharacterChatModelItemResp struct {
	// 主键ID
	ID int64 `json:"id"` // 主键ID
	// 模型名称
	Name string `json:"name"` // 模型名称
	// 标签
	Tags []string `json:"tags"` // 标签
	// 说明文案
	Intro string `json:"intro"` // 说明文案
	// 收费列表
	ChargeList []*AiCharacterChatModelChargeInfoItem `json:"charge_list"` // 收费列表
}

// 收费信息
type AiCharacterChatModelChargeInfoItem struct {
	// 收费用户 0所有 1普通用户 2订阅用户
	ChargeUserType int32 `json:"charge_user_type"` // 收费用户 0所有 1普通用户 2订阅用户
	// 收费类型 1 按次收费，2每日免费X次
	ChargeType int32 `json:"charge_type"` // 收费类型 1 按次收费，2每日免费X次
	// 收费值
	ChargeValue float64 `json:"charge_value"` // 收费值
}
