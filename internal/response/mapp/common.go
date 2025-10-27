package mapp

type UploadPresignedUrlResponse struct {
	PreSignedUrl string `json:"pre_signed_url" validate:"required"`
	EndpointUrl  string `json:"endpoint_url" validate:"required"`
}

type LocationInfoResp struct {
	ParentID int                 `json:"parent_id"` // 父级位置ID
	List     []*LocationInfoItem `json:"list"`      // 位置列表
}

type LocationInfoItem struct {
	ID   int    `json:"id"`   // 位置ID
	Name string `json:"name"` // 位置名称
	Type int    `json:"type"` // 位置类型 1: 国家 2: 省份 3: 城市
}
