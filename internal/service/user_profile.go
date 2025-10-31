package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	_const "ohayo/internal/common/consts"
	"ohayo/internal/model"
	request "ohayo/internal/request/mapp"

	"gorm.io/gorm"
)

// UserProfileService 用户服务
type UserProfileService struct {
	BaseService
}

// NewUserProfileService 创建新的用户服务实例
func NewUserProfileService(ctx context.Context, db *gorm.DB) *UserProfileService {
	return &UserProfileService{BaseService: BaseService{db: db, ctx: ctx}}
}

// SubmitUserProfile 提交个人信息
func (s *UserProfileService) SubmitUserProfile(req *request.SubmitProfileReq) (int, error) {
	user, err := NewUserService(s.ctx, s.db).GetUserById(req.UserId)
	if err != nil {
		return 0, err
	}
	if user.IsSubmitProfile == _const.Yes {
		return 0, errors.New("请勿重复提交个人信息")
	}
	job, err := NewJobConfigService(s.ctx, s.db).GetJobConfigById(req.JobId)
	if err != nil {
		return 0, err
	}
	if job == nil {
		return 0, errors.New("职业配置不存在")
	}
	if job.Name != req.JobName && job.ID != model.JobConfigOtherJobId {
		return 0, errors.New("职业配置与输入不一致")
	}

	imageStr, err := json.Marshal(req.Images)
	if err != nil {
		return 0, err
	}
	timeNow := int(time.Now().Unix())
	item := &model.UserProfile{
		UserID:                req.UserId,
		Birth:                 req.Birth,
		Nickname:              req.Nickname,
		Images:                string(imageStr),
		Intro:                 req.Intro,
		Height:                req.Height,
		EducationLevel:        req.EducationLevel,
		Gender:                req.Gender,
		FindGender:            req.FindGender,
		PersonalityType:       req.PersonalityType,
		FindLocationCityIds:   req.FindLocationCityIds,
		FindEducationLevels:   req.FindEducationLevels,
		FindBodyTypes:         req.FindBodyTypes,
		FindOtherIntro:        req.FindOtherIntro,
		HomeLocationCountryId: req.HomeLocationCountryId,
		HomeLocationStateId:   req.HomeLocationStateId,
		HomeLocationCityId:    req.HomeLocationCityId,
		BodyType:              req.BodyType,
		LifeIntro:             req.LifeIntro,
		HobbyIntro:            req.HobbyIntro,
		LifeStyleIntro:        req.LifeStyleIntro,
		FindAgeMin:            req.FindAgeMin,
		FindAgeMax:            req.FindAgeMax,
		FindHeightMin:         req.FindHeightMin,
		FindHeightMax:         req.FindHeightMax,
		School:                req.School,
		JobId:                 req.JobId,
		JobName:               req.JobName,
		IncomeType:            req.IncomeType,
		IncomeDisplay:         req.IncomeDisplay,
		IsStable:              req.IsStable,
		Email:                 req.Email,
		IsFake:                user.IsFake,
		CreateTime:            timeNow,
		UpdateTime:            timeNow,
	}
	err = s.db.Model(&model.UserProfile{}).Create(item).Error
	if err != nil {
		return 0, err
	}

	return item.ID, s.db.Model(&model.User{}).Where("id = ?", req.UserId).Updates(
		map[string]interface{}{
			"is_submit_profile": _const.Yes,
			"gender":            req.Gender,
		}).Error
}

// UpdateUserProfile 更新个人信息
func (s *UserProfileService) UpdateUserProfile(req *request.UpdateProfileReq) (int, error) {
	profile, err := s.GetUserProfile(req.UserId)
	if err != nil {
		return 0, err
	}
	updateProfile := map[string]interface{}{}
	if req.Nickname != "" {
		updateProfile["nickname"] = req.Nickname
	}
	if req.FindGender != 0 {
		updateProfile["find_gender"] = req.FindGender
	}
	if req.School != "" {
		updateProfile["school"] = req.School
	}
	if req.JobId != 0 {
		updateProfile["job_id"] = req.JobId
		job, err := NewJobConfigService(s.ctx, s.db).GetJobConfigById(req.JobId)
		if err != nil {
			return 0, err
		}
		if job == nil {
			return 0, errors.New("职业配置不存在")
		}
		if job.Name != req.JobName && job.ID != model.JobConfigOtherJobId {
			return 0, errors.New("职业配置与输入不一致")
		}
		updateProfile["job_name"] = req.JobName
	}
	if req.EducationLevel != 0 {
		updateProfile["education_level"] = req.EducationLevel
	}
	if req.IncomeType != 0 {
		updateProfile["income_type"] = req.IncomeType
	}
	if req.Email != "" {
		updateProfile["email"] = req.Email
	}
	if len(req.Images) > 0 {
		imageStr, err := json.Marshal(req.Images)
		if err != nil {
			return 0, err
		}
		updateProfile["images"] = string(imageStr)
	}
	if req.Intro != "" {
		updateProfile["intro"] = req.Intro
	}
	if req.FindAgeMin != 0 {
		updateProfile["find_age_min"] = req.FindAgeMin
	}
	if req.FindAgeMax != 0 {
		updateProfile["find_age_max"] = req.FindAgeMax
	}
	if req.FindHeightMin != 0 {
		updateProfile["find_height_min"] = req.FindHeightMin
	}
	if req.FindHeightMax != 0 {
		updateProfile["find_height_max"] = req.FindHeightMax
	}
	if req.Height != 0 {
		updateProfile["height"] = req.Height
	}
	if req.BodyType != 0 {
		updateProfile["body_type"] = req.BodyType
	}
	if req.PersonalityType != 0 {
		updateProfile["personality_type"] = req.PersonalityType
	}
	if req.LocationCityId != 0 {
		updateProfile["location_city_id"] = req.LocationCityId
	}
	if req.HomeLocationCountryId != 0 {
		updateProfile["home_location_country_id"] = req.HomeLocationCountryId
	}
	if req.HomeLocationStateId != 0 {
		updateProfile["home_location_state_id"] = req.HomeLocationStateId
	}
	if req.HomeLocationCityId != 0 {
		updateProfile["home_location_city_id"] = req.HomeLocationCityId
	}
	if len(req.FindLocationCityIds) > 0 {
		updateProfile["find_location_city_ids"] = req.FindLocationCityIds
	}
	if len(req.FindEducationLevels) > 0 {
		updateProfile["find_education_levels"] = req.FindEducationLevels
	}
	if len(req.FindBodyTypes) > 0 {
		updateProfile["find_body_types"] = req.FindBodyTypes
	}
	if req.FindOtherIntro != "" {
		updateProfile["find_other_intro"] = req.FindOtherIntro
	}
	if req.IncomeDisplay != 0 {
		updateProfile["income_display"] = req.IncomeDisplay
	}
	if req.LifeIntro != "" {
		updateProfile["life_intro"] = req.LifeIntro
	}
	if req.HobbyIntro != "" {
		updateProfile["hobby_intro"] = req.HobbyIntro
	}
	if req.LifeStyleIntro != "" {
		updateProfile["life_style_intro"] = req.LifeStyleIntro
	}
	if req.IsStable != 0 {
		updateProfile["is_stable"] = req.IsStable
	}
	// 更新profile
	err = s.db.Model(&model.UserProfile{}).Where("user_id = ?", req.UserId).Updates(updateProfile).Error
	if err != nil {
		return 0, err
	}

	return profile.ID, nil
}

// UpdateProfileTag 更新用户标签
func (s *UserProfileService) UpdateProfileTag(userId int, tags []string, tagType int) error {
	var item model.UserProfile
	err := s.db.Model(&model.UserProfile{}).Where("user_id = ?", userId).First(&item).Error
	if err != nil {
		return err
	}

	tagIds, err := NewProfileTagService(s.ctx, s.db).FindOrCreateTag(tags, tagType)
	if err != nil {
		return err
	}

	err = NewProfileTagService(s.ctx, s.db).CreateUserProfileTags(item.ID, tagIds, tagType)
	if err != nil {
		return err
	}

	return nil
}

// GetUserProfile 获取用户个人信息
func (s *UserProfileService) GetUserProfile(userId int) (*model.UserProfile, error) {
	var userProfile model.UserProfile
	err := s.db.Model(&model.UserProfile{}).Preload("ProfileTags").Where("user_id = ?", userId).First(&userProfile).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &userProfile, err
		}
		return nil, err
	}
	return &userProfile, nil
}
