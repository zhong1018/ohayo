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

// GetUserSignUpedStatusMap
func (s *UserSignUpService) GetUserSignUpedStatusMap(userId int) map[int]int {
	if userId <= 0 {
		return map[int]int{}
	}
	var userSignUps []model.UserSignUp
	err := s.db.Model(&model.UserSignUp{}).Where("user_id = ?", userId).Find(&userSignUps).Error
	if err != nil {
		wslogger.Errorf("GetUserSignUpedStatusMap err: %v", err)
		return map[int]int{}
	}
	statusMap := map[int]int{}
	for _, userSignUp := range userSignUps {
		statusMap[userSignUp.ActivityID] = userSignUp.Status
	}
	return statusMap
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
