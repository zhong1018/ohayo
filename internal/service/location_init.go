package service

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"os"

	"gorm.io/gorm"

	"ohayo/internal/model"
)

type LocationInitService struct {
	db *gorm.DB
}

func NewLocationInitService(db *gorm.DB) *LocationInitService {
	return &LocationInitService{db: db}
}

// 初始化位置数据
func (s *LocationInitService) InitFromXML(ctx context.Context, xmlFilePath string) error {
	// 打开XML文件
	file, err := os.Open(xmlFilePath)
	if err != nil {
		return fmt.Errorf("打开XML文件失败: %v", err)
	}
	defer file.Close()

	// 读取XML内容
	data, err := io.ReadAll(file)
	if err != nil {
		return fmt.Errorf("读取XML文件失败: %v", err)
	}

	// 解析XML
	var localist model.CNLocalist
	if err := xml.Unmarshal(data, &localist); err != nil {
		return fmt.Errorf("解析XML失败: %v", err)
	}

	// 清空现有数据
	if err := s.db.Exec("TRUNCATE TABLE location").Error; err != nil {
		return fmt.Errorf("清空表失败: %v", err)
	}

	// 处理国家数据
	for _, country := range localist.Countries {
		if err := s.processCountry(ctx, country); err != nil {
			return fmt.Errorf("处理国家 %s 失败: %v", country.Name, err)
		}
	}

	return nil
}

// 处理国家数据
func (s *LocationInitService) processCountry(ctx context.Context, country model.Country) error {
	// 插入国家记录
	countryLocation := model.Location{
		Name:     country.Name,
		Type:     1, // 国家类型
		ParentID: 0, // 国家没有父级
	}

	if err := s.db.Create(&countryLocation).Error; err != nil {
		return fmt.Errorf("插入国家失败: %v", err)
	}

	// 处理有省份的国家
	if len(country.States) > 0 {
		for _, state := range country.States {
			if err := s.processState(ctx, state, countryLocation.ID); err != nil {
				return fmt.Errorf("处理省份 %s 失败: %v", state.Name, err)
			}
		}
	}

	return nil
}

// 处理省份数据
func (s *LocationInitService) processState(ctx context.Context, state model.State, countryID int) error {
	// 插入省份记录
	parentId := countryID
	if state.Name != "" {
		stateLocation := model.Location{
			Name:     state.Name,
			Type:     2, // 省份类型
			ParentID: countryID,
		}

		if err := s.db.Create(&stateLocation).Error; err != nil {
			return fmt.Errorf("插入省份失败: %v", err)
		}
		parentId = stateLocation.ID
	}

	// 处理城市数据
	for _, city := range state.Cities {
		if err := s.processCity(ctx, city, parentId); err != nil {
			return fmt.Errorf("处理城市 %s 失败: %v", city.Name, err)
		}
	}

	return nil
}

// 处理城市数据
func (s *LocationInitService) processCity(ctx context.Context, city model.City, parentID int) error {
	// 插入城市记录
	cityLocation := model.Location{
		Name:     city.Name,
		Type:     3, // 城市类型
		ParentID: parentID,
	}

	if err := s.db.Create(&cityLocation).Error; err != nil {
		return fmt.Errorf("插入城市失败: %v", err)
	}

	return nil
}
