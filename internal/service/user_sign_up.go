package service

import (
	"context"
	"errors"

	"ohayo/internal/model"
	"ohayo/pkg/wslogger"

	"gorm.io/gorm"
)

// UserSignUpService 用户服务
type UserSignUpService struct {
	BaseService
}

// NewUserSignUpService 创建新的用户服务实例
func NewUserSignUpService(ctx context.Context, db *gorm.DB) *UserSignUpService {
	return &UserSignUpService{BaseService: BaseService{db: db, ctx: ctx}}
}

// GetUserSignUpedActivityIds
func (s *UserSignUpService) GetUserSignUpedActivityIds(userId int) []int {
	if userId <= 0 {
		return []int{}
	}
	var activityIds []int
	err := s.db.Model(&model.UserSignUp{}).Where("user_id = ? and status = ?", userId, model.UserSignUpStatusCompleted).Pluck("activity_id", &activityIds).Error
	if err != nil {
		wslogger.Errorf("GetUserSignUpedActivityIds err: %v", err)
		return nil
	}
	return activityIds
}

// GetOfflineUserSignUpedActivityIds
func (s *UserSignUpService) GetOfflineUserSignUpedActivityIds(userId int) []int {
	if userId <= 0 {
		return []int{}
	}
	var activityIds []int
	err := s.db.Model(&model.UserSignUp{}).Where("user_id = ?", userId).Pluck("activity_id", &activityIds).Error
	if err != nil {
		wslogger.Errorf("GetUserSignUpedActivityIds err: %v", err)
		return nil
	}
	return activityIds
}

// GetUserSignUp
func (s *UserSignUpService) GetUserSignUp(userId int, activityId int) (*model.UserSignUp, error) {
	var userSignUp model.UserSignUp
	if err := s.db.Where("user_id = ? and activity_id = ?", userId, activityId).First(&userSignUp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &userSignUp, nil
}

// UpdateSignUpStatus
func (s *UserSignUpService) UpdateSignUpStatus(userId int, activityId int, status int) error {
	return s.db.Model(&model.UserSignUp{}).Where("user_id = ? and activity_id = ?", userId, activityId).Update("status", status).Error
}
