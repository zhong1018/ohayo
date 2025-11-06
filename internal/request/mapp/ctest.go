package mapp

type UploadFileToR2 struct {
	UploadScene int `form:"upload_scene" validate:"required"` // 上传场景 1.用户个人信息图片 2.活动banner 3.职业配置icon
}

type SignUpAfterPayReq struct {
	ActivityId int `json:"activity_id" validate:"required"` // 活动id
	UserId     int `json:"user_id" validate:"required"`      // 用户id
}
