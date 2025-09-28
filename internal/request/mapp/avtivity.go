package mapp

import (
	"ohayo/internal/request"
)

type ListActivityReq struct {
	request.PageReq
	UserId int `json:"-"` // 用户ID
}

type DetailActivityReq struct {
	ActivityId int `json:"activity_id" validate:"required" message:"required:活动ID不能为空"`
}

type SignUpActivityReq struct {
	ActivityId int `json:"activity_id" validate:"required" message:"required:活动ID不能为空"`
	UserId     int `json:"-"` // 用户ID
}
