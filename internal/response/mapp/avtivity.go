package mapp

import (
	"ohayo/internal/model"
	"ohayo/internal/request"
)

type ListActivityResp struct {
	List []*model.Activity `json:"list"`
	request.PageReq
}

type SignUpActivityResp struct {
	PrepayID string `json:"prepay_id"` // 预订单id
}
