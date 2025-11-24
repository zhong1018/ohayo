package mapp

type UploadPresignedUrlRequest struct {
	FileExt     string `json:"file_ext" validate:"required"`     // 文件扩展名
	UploadScene int    `json:"upload_scene" validate:"required"` // 上传场景 1.用户个人信息图片 2.活动banner
}

type LocationInfoReq struct {
	ParentID int `json:"parent_id"` // 父级位置ID 0的话查国家 其他的传具体id
}

type InitTagListReq struct {
	ExperienceTags      []string `json:"experience_tags"`       // 经历标签
	InterestTags        []string `json:"interest_tags"`         // 兴趣标签
	LoveExpectationTags []string `json:"love_expectation_tags"` // 恋爱标签
	LifeStyleTags       []string `json:"life_style_tags"`       // 生活方式标签
}

type GetJSSdkConfigReq struct {
	URL string `json:"url" validate:"required" message:"required:URL不能为空"` // 当前网页的URL，不包含#及其后面部分
}
