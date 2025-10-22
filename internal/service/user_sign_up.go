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

// GetUserSignUpedProfileMap
func (s *UserSignUpService) GetUserSignUpedProfileMap(userId int, activitys []*model.Activity) map[int][]*model.UserProfile {
	if len(activitys) <= 0 {
		return map[int][]*model.UserProfile{}
	}
	userProfile, err := NewUserProfileService(s.ctx, s.db).GetUserProfile(userId)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		wslogger.Errorf("GetUserSignUpedProfileMap err: %v", err)
		return map[int][]*model.UserProfile{}
	}
	activityIds := []int{}
	for _, activity := range activitys {
		activityIds = append(activityIds, activity.ID)
	}
	var userSignUps []model.UserSignUp
	var findOrder string
	// 要根据user_profile的FindGender喜好进行排序 然后再按照is_fake 进行排序 最后按照报名时间进行排序
	if userProfile.FindGender == model.UserProfileGenderMale {
		findOrder = "user_profile.gender asc, "
	} else if userProfile.FindGender == model.UserProfileGenderFemale {
		findOrder = "user_profile.gender desc, "
	}
	err = s.db.Model(&model.UserSignUp{}).Preload("UserProfile.ProfileTags").
		Joins("left join user_profile ON user_sign_up.user_id = user_profile.user_id").
		Where("activity_id in ? and status = ?", activityIds, model.UserSignUpStatusCompleted).
		Order(
			findOrder +
				"user_profile.is_fake desc, " +
				"user_sign_up.completed_time desc, " +
				"user_sign_up.id desc").
		Find(&userSignUps).Error
	if err != nil {
		wslogger.Errorf("GetUserSignUpedProfileMap err: %v", err)
		return map[int][]*model.UserProfile{}
	}
	profileMap := map[int][]*model.UserProfile{}
	for _, userSignUp := range userSignUps {
		profileMap[userSignUp.ActivityID] = append(profileMap[userSignUp.ActivityID], userSignUp.UserProfile)
	}
	return profileMap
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
