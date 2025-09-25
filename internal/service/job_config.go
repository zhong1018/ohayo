package service

import (
	"context"
	"ohayo/internal/model"

	"gorm.io/gorm"
)

type JobConfigService struct {
	ctx context.Context
	db  *gorm.DB
}

func NewJobConfigService(ctx context.Context, db *gorm.DB) *JobConfigService {
	return &JobConfigService{
		ctx: ctx,
		db:  db,
	}
}

// GetAllOrderBySort
func (s *JobConfigService) GetAllOrderBySort() ([]*model.JobConfig, error) {
	var list []*model.JobConfig
	err := s.db.Model(&model.JobConfig{}).Order("sort asc").Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

// GetJobConfigById
func (s *JobConfigService) GetJobConfigById(id int) (*model.JobConfig, error) {
	var job model.JobConfig
	err := s.db.Model(&model.JobConfig{}).Where("id = ?", id).First(&job).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}
