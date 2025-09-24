package mapp

type UploadPresignedUrlRequest struct {
	FileExt     string `json:"file_ext" validate:"required"`     // 文件扩展名
	UploadScene int    `json:"upload_scene" validate:"required"` // 上传场景 1.用户个人信息图片 2.活动banner
}
