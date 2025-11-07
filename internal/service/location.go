package service

import (
	"context"

	"ohayo/internal/model"
	"ohayo/pkg/utils"

	"gorm.io/gorm"
)

type LocationService struct {
	ctx context.Context
	db  *gorm.DB
}

// NewLocationService
// @Description:
// @param ctx
// @param db
// @return *LocationService
// @since 2025-06-03 11:03:34
func NewLocationService(ctx context.Context, db *gorm.DB) *LocationService {
	return &LocationService{ctx: ctx, db: db}
}

// GetLocationByParentID
// @Description: 获取位置信息
// @param req
// @return *response.LocationInfoResp
// @since 2025-06-03 11:03:34
func (s *LocationService) GetLocationByParentID(parentID int) ([]*model.Location, error) {
	var locations []*model.Location
	err := s.db.Where("parent_id = ?", parentID).Order("sort desc, abbr asc").Find(&locations).Error
	if err != nil {
		return nil, err
	}
	return locations, nil
}

// GetMapByIds
// @Description: 根据ID列表获取位置信息映射
// @param ids
// @return map[int]*model.Location
// @since 2025-06-03 11:03:34
func (s *LocationService) GetMapByIds(ids []int) (map[int]*model.Location, error) {
	var locations []*model.Location
	err := s.db.Where("id IN ?", ids).Find(&locations).Error
	if err != nil {
		return nil, err
	}
	locationMap := make(map[int]*model.Location)
	for _, location := range locations {
		locationMap[location.ID] = location
	}
	return locationMap, nil
}

// InitLocationAbbr
// @Description: 初始化位置缩写
// @since 2025-06-03 11:03:34
func (s *LocationService) InitLocationAbbr() error {
	var items []*model.Location
	err := s.db.Find(&items).Error
	if err != nil {
		return err
	}
	for _, item := range items {
		abbr := utils.ToPinyinInitials(item.Name)
		err = s.db.Debug().Model(&model.Location{}).Where("id = ?", item.ID).Update("abbr", abbr).Error
		if err != nil {
			return err
		}
	}

	return nil
}
