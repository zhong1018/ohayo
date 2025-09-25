package service

import (
	"context"

	"ohayo/internal/model"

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
	var activityIds []int
	s.db.Model(&model.UserSignUp{}).Where("user_id = ? and status", userId, model.UserSignUpStatusCompleted).Pluck("activity_id", &activityIds)
	return activityIds
}

// UpdateSignUpStatus
func (s *UserSignUpService) UpdateSignUpStatus(userId int, activityId int, status int) error {
	return s.db.Model(&model.UserSignUp{}).Where("user_id = ? and activity_id = ?", userId, activityId).Update("status", status).Error
}
