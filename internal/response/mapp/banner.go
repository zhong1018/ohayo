package mapp

type ListBannerResp struct {
	List []*BannerListItem `json:"list"`
}

type DetailBannerResp struct {
	Item *BannerItem `json:"item"`
}

type BannerListItem struct {
	ID        int    `json:"id"`        // 主键ID
	BannerImg string `json:"banner_img"` // 背景图片
}

type BannerItem struct {
	ID       int    `json:"id"`        // 主键ID
	Title    string `json:"title"`     // 横幅标题
	Desc     string `json:"desc"`      // 横幅描述
	BannerImg string `json:"banner_img"` // 背景图片
	Status   int    `json:"status"`    // 活动状态 1.启用 2.禁用
	JumpUri  string `json:"jump_uri"`  // 跳转路径
}
