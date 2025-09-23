package mapp

import "ohayo/internal/request"

type GetUserAccountBalanceResponse struct {
	Balance float64 `json:"balance"` // 账户余额
}

type UserAccountRecordItem struct {
	ChangeType     int     `json:"change_type"`     // 变动类型：1增加 2减少
	ChangeAmount   float64 `json:"change_amount"`   // 变动金额
	OperateContent string  `json:"operate_content"` // 操作原因
	CreateTime     int     `json:"create_time"`     // 创建时间
}

// ListAccountRecordResponse 响应参数
type ListAccountRecordResponse struct {
	List []*UserAccountRecordItem `json:"list"`
	request.PageReq
}
