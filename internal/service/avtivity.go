package service

import (
	"context"
	"fmt"

	"ohayo/internal/model"
	request "ohayo/internal/request"

	"gorm.io/gorm"
)

// ActivityService 活动服务
type ActivityService struct {
	BaseService
}

// NewActivityService 创建新的活动服务实例
func NewActivityService(ctx context.Context, db *gorm.DB) *ActivityService {
	return &ActivityService{BaseService: BaseService{db: db, ctx: ctx}}
}

type ActivitySearchParam struct {
	ID     uint
	Fields []string
	Limit  int
	// 分页支持
	PageReq *request.PageReq
	SortReq *request.SortReq
}

// getDbByFilter 根据查询条件构建db
func (s *ActivityService) getDbByFilter(param *ActivitySearchParam) *gorm.DB {
	db := s.db.Model(&model.Activity{})

	if param.PageReq != nil {
		db = db.Scopes(model.SetPage(*param.PageReq))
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
		db = db.Order("start_time desc")
	}

	return db
}

// List 获取活动列表
func (s *ActivityService) List(param *ActivitySearchParam) ([]*model.Activity, error) {
	var results []*model.Activity
	db := s.getDbByFilter(param)
	err := db.Find(&results).Error
	if err != nil {
		return nil, err
	}
	return results, nil
}
