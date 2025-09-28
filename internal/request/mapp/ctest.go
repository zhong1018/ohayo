package mapp

type UploadFileToR2 struct {
	UploadScene int `json:"upload_scene" validate:"required"` // 上传场景 1.用户个人信息图片 2.活动banner 3.职业配置icon
}
