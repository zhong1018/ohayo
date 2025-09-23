package mapp

import (
	"ohayo/internal/request"
)

// GetRecommendListResp 获取推荐列表响应
type GetRecommendListResp struct {
	// 数据版本
	DataVersion string `json:"data_version"`
	// 列表
	List []*AiCharacterData `json:"list"`
	// 分页请求
	request.PageReq
}

// GetHottestListResp 获取热度列表响应
type GetHottestListResp struct {
	// 数据版本
	DataVersion string `json:"data_version"`
	// 列表
	List []*AiCharacterData `json:"list"`
	// 分页请求
	request.PageReq
}

// GetHomeRecommendListResp 获取首页推荐列表响应
type GetHomeRecommendListResp struct {
	// 数据版本
	DataVersion string `json:"data_version"`
	// 最后位置
	LastPosition int `json:"last_position"`
	// 列表
	List []*AiCharacterData `json:"list"`
	// 分页请求
	request.PageReq
}
