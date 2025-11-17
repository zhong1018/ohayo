package service

import (
	"context"
	"fmt"

	"ohayo/internal/model"
	"ohayo/internal/request"

	"gorm.io/gorm"
)

// BannerService 横幅服务
type BannerService struct {
	BaseService
}

// NewBannerService 创建新的横幅服务实例
func NewBannerService(ctx context.Context, db *gorm.DB) *BannerService {
	return &BannerService{BaseService: BaseService{db: db, ctx: ctx}}
}

type BannerSearchParam struct {
	ID      uint
	Status  int
	Fields  []string
	Limit   int
	PageReq *request.PageReq
	SortReq *request.SortReq
}

// getDbByFilter 根据查询条件构建db
func (s *BannerService) getDbByFilter(param *BannerSearchParam) *gorm.DB {
	db := s.db.Model(&model.Banner{})

	if param.Status > 0 {
		db = db.Where("status = ?", param.Status)
	}

	if param.ID > 0 {
		db = db.Where("id = ?", param.ID)
	}

	if len(param.Fields) > 0 {
		db = db.Select(param.Fields)
	}

	if param.Limit > 0 {
		db = db.Limit(param.Limit)
	}

	if param.SortReq != nil && param.SortReq.Sort.Field != "" {
		db = db.Order(fmt.Sprintf("%s %s", param.SortReq.Sort.Field, param.SortReq.Sort.Type))
	} else {
		// 默认排序
		db = db.Order("id desc")
	}

	return db
}

// List 获取横幅列表
func (s *BannerService) List(param *BannerSearchParam) ([]*model.Banner, error) {
	var results []*model.Banner
	db := s.getDbByFilter(param)
	err := db.Find(&results).Error
	if err != nil {
		return nil, err
	}
	return results, nil
}

// GetById 根据ID获取横幅
func (s *BannerService) GetById(id int) (*model.Banner, error) {
	var result *model.Banner
	err := s.db.Model(&model.Banner{}).Where("id = ?", id).First(&result).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}
