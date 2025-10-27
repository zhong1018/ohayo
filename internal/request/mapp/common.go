package mapp

type UploadPresignedUrlRequest struct {
	FileExt     string `json:"file_ext" validate:"required"`     // 文件扩展名
	UploadScene int    `json:"upload_scene" validate:"required"` // 上传场景 1.用户个人信息图片 2.活动banner
}

type LocationInfoReq struct {
	ParentID int `json:"parent_id"` // 父级位置ID 0的话查国家 其他的传具体id
}
