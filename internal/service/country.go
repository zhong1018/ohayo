package service

import (
	"context"
	"fmt"

	"ohayo/internal/model"
	"ohayo/internal/request"

	"gorm.io/gorm"
)

// CommonCountrySearchParam 用户查询参数
type CommonCountrySearchParam struct {
	ID     int
	IDS    []int
	Status int
	Code   string

	// 排序支持
	SortBy  string // 字段名
	SortAsc bool   // 是否升序

	// 分页支持
	Page *request.PageReq
}

// CommonCountryService 用户服务
type CommonCountryService struct {
	BaseService
}

// NewCommonCountryService 创建新的用户服务实例
func NewCommonCountryService(ctx context.Context, db *gorm.DB) *CommonCountryService {
	return &CommonCountryService{BaseService: BaseService{db: db, ctx: ctx}}
}

// getDbByFilter 根据查询条件构建db
func (s *CommonCountryService) getDbByFilter(param *CommonCountrySearchParam) *gorm.DB {
	db := s.db.Model(&model.CommonCountry{})

	if param.Page != nil {
		db = db.Scopes(model.SetPage(*param.Page))
	}

	if param.ID > 0 {
		db = db.Where("id = ?", param.ID)
	}

	if param.Status > 0 {
		db = db.Where("status = ?", param.Status)
	}

	if param.Code != "" {
		db = db.Where("code = ?", param.Code)
	}

	if param.SortBy != "" {
		order := "DESC"
		if param.SortAsc {
			order = "ASC"
		}
		db = db.Order(fmt.Sprintf("%s %s", param.SortBy, order))
	}

	return db
}

// Get 获取用户
func (s *CommonCountryService) Get(param *CommonCountrySearchParam) (*model.CommonCountry, error) {
	var result model.CommonCountry
	err := s.getDbByFilter(param).Limit(1).Find(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// List 获取用户列表
func (s *CommonCountryService) List(param *CommonCountrySearchParam) ([]*model.CommonCountry, error) {
	var results []*model.CommonCountry
	db := s.getDbByFilter(param)
	err := db.Find(&results).Error
	if err != nil {
		return nil, err
	}
	return results, nil
}

// Create 创建用户
func (s *CommonCountryService) Create(userInfo *model.CommonCountry) error {
	return s.db.Create(userInfo).Error
}

// GetCountryIdByCode
// @Description: 通过CODE获取国家ID
// @receiver repo
// @param ctx
// @param code
// @return int
// @return error
// @since 2025-04-16 11:30:15
func (s *CommonCountryService) GetCountryIdByCode(code string) (int, error) {
	countryInfo, err := s.Get(&CommonCountrySearchParam{
		Code: code,
	})

	if err != nil {
		return 0, err
	}

	return countryInfo.ID, nil
}

// GetDefaultCountryId
// @Description: 获取默认国家ID
// @receiver repo
// @param ctx
// @return int
// @return error
// @since 2025-04-16 11:34:50
func (s *CommonCountryService) GetDefaultCountryId() int {

	// 先直接写死返回ID
	return model.DefaultCountryID
}
