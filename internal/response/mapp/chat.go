package mapp

type GetChangeNotifyResp struct {
	// 通知消息
	ChangeMsg string `json:"change_msg"`
	// 通知类型 0 // 无变更 1 角色信息变更 2 聊天模型变更
	ChangeType int `json:"change_type"`
}

type GetCharacterDataDiffResp struct {
	// 聊天id
	ChatId int64 `json:"chat_id"`
	// 变更字段列表
	ChangeFieldList []string `json:"change_field_list"`
	// 变更模型名称
	ChangeModelName string `json:"change_model_name"`
}
