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

type ViewActivityProfileReq struct {
	ActivityId int `json:"activity_id" validate:"required" message:"required:活动ID不能为空"`
	ViewUserId int `json:"view_user_id" validate:"required" message:"required:查看用户ID不能为空"`
	UserId     int `json:"-"` // 用户ID
}

type SignUpActivityReq struct {
	ActivityId int `json:"activity_id" validate:"required" message:"required:活动ID不能为空"`
	UserId     int `json:"-"` // 用户ID
}

type FakerSignUpActivityReq struct {
	ActivityId int `json:"activity_id" validate:"required" message:"required:活动ID不能为空"`
	ManCount   int `json:"man_count"`   // 假报名男生数
	WoManCount int `json:"woman_count"` // 假报名女生数
}

type MyActivityListReq struct {
	request.PageReq
	TabType int `json:"tab_type" validate:"required|enum:1,2" message:"required:tab类型不能为空|enum:tab类型只能为1或2"` // 1.即将举办 2.往期
}
