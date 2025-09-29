package manage

import "ohayo/internal/request"

type UserProfileListReq struct {
	request.PageReq
}

type UserProfileDetailReq struct {
	UserID int `json:"user_id" validate:"required" message:"required:用户ID不能为空"`
}

type UserProfileUpdateReq struct {
	UserID int `json:"user_id" validate:"required" message:"required:用户ID不能为空"`
}
