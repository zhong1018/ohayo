package mapp

type ListBannerReq struct {
	// 无需请求参数，列表不需要分页
}

type DetailBannerReq struct {
	BannerId int `form:"banner_id" validate:"required" message:"required:横幅ID不能为空"`
}
