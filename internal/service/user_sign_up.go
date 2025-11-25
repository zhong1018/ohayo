package service

import (
	"context"
	"errors"

	_const "ohayo/internal/common/consts"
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
func (s *UserSignUpService) GetUserSignUpedProfileMap(userProfile *model.UserProfile, activitys []*model.Activity) map[int][]*model.UserProfile {
	if len(activitys) <= 0 {
		return map[int][]*model.UserProfile{}
	}
	activityIds := []int{}
	for _, activity := range activitys {
		activityIds = append(activityIds, activity.ID)
	}
	var userSignUps []model.UserSignUp
	var findOrder string
	// 要根据user_profile的FindGender喜好进行排序 然后再按照is_fake 进行排序 最后按照报名时间进行排序
	switch userProfile.FindGender {
	case model.UserProfileGenderMale:
		findOrder = "user_profile.gender asc, "
	case model.UserProfileGenderFemale:
		findOrder = "user_profile.gender desc, "
	}
	err := s.db.Model(&model.UserSignUp{}).Preload("UserProfile.ProfileTags").
		Joins("left join user_profile ON user_sign_up.user_id = user_profile.user_id").
		Where("activity_id in ? and status in ?", activityIds, []int{
			model.UserSignUpStatusCompleted, model.UserSignUpStatusCheckedIn, model.UserSignUpStatusAttended}).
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

// CheckUserSignUped 检查用户是否报名完成
func (s *UserSignUpService) CheckUserSignUped(activityId int, userId int, viewUserId int) error {
	activity, err := NewActivityService(s.ctx, s.db).Detail(activityId)
	if err != nil {
		return err
	}
	if activity.IsSignInEnd == _const.No {
		return errors.New("还未过签到结束时间,无法查看嘉宾资料")
	}
	userSignUp, err := s.GetUserSignUp(userId, activityId)
	if err != nil {
		return err
	}
	if userSignUp == nil {
		return errors.New("用户未报名")
	}
	if userSignUp.Status != model.UserSignUpStatusCompleted {
		return errors.New("用户未报名完成")
	}
	if viewUserId != userId {
		viewUserSignUp, err := s.GetUserSignUp(viewUserId, activityId)
		if err != nil {
			return err
		}
		if viewUserSignUp == nil {
			return errors.New("嘉宾未报名")
		}
		if viewUserSignUp.Status != model.UserSignUpStatusCompleted {
			return errors.New("嘉宾未报名完成")
		}
	}
	return nil
}

// GetUserSignUpActivitiesWithPage 获取用户报名的活动列表（分页）
// tabType: 1=即将举办（未结束的活动），2=往期（已结束的活动）
func (s *UserSignUpService) GetUserSignUpActivitiesWithPage(userId int, tabType int, currentPage int, pageSize int) ([]*model.UserSignUp, int64, error) {

	// 构建基础查询，排除已取消的报名，但包含已过期的报名
	query := s.db.Model(&model.UserSignUp{}).
		Joins("LEFT JOIN activity ON user_sign_up.activity_id = activity.id").
		Where("user_sign_up.user_id = ? AND user_sign_up.status != ?", userId, model.UserSignUpCanceled)

	// 根据 tabType 添加时间筛选
	switch tabType {
	case 1:
		// 即将举办：活动未结束
		query = query.Where("activity.status in ?", []int{model.ActivityStatusOpen, model.ActivityStatusClose})
	case 2:
		// 往期：活动已结束
		query = query.Where("activity.status = ?", model.ActivityStatusEnd)
	}

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 计算 offset
	offset := (currentPage - 1) * pageSize

	// 分页查询
	var userSignUps []*model.UserSignUp
	err := query.
		Preload("Activity").
		Order("activity.start_time DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&userSignUps).Error

	if err != nil {
		return nil, 0, err
	}

	return userSignUps, total, nil
}
