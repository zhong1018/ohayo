package user_profile

import (
	"context"
	"encoding/json"
	"errors"

	"gorm.io/gorm"

	"ohayo/internal/common/consts"
	"ohayo/internal/model"
	request "ohayo/internal/request/mapp"
	response "ohayo/internal/response/mapp"
	"ohayo/internal/service"
)

// @Title:
// @UserProfileor: MingQun Zhang
// @Date: 2024/5/23 17:23

// UserProfileLogic
// @Description:
type UserProfileLogic struct {
	BaseLogic
}

// NewUserProfileLogic
// @Description:
// @param db
// @return *UserProfileLogic
// @since 2024-05-23 18:03:32
func NewUserProfileLogic(ctx context.Context, db *gorm.DB) *UserProfileLogic {
	return &UserProfileLogic{BaseLogic{ctx: ctx, db: db}}
}

// SubmitUserProfile
// @Description: 提交个人信息
// @since 2024-09-12 18:44:28
func (l *UserProfileLogic) SubmitUserProfile(req *request.SubmitProfileReq) error {
	if len(req.ExperienceTags)+len(req.InterestTags)+len(req.LoveExpectationTags)+len(req.LifeStyleTags) > 10 {
		return errors.New("标签数量不能大于10个")
	}
	profileId, err := service.NewUserProfileService(l.ctx, l.db).SubmitUserProfile(req)
	if err != nil {
		return err
	}
	err = service.NewProfileTagService(l.ctx, l.db).CreateUserProfileTags(profileId, req.ExperienceTags, model.ProfileTagTypeExperience)
	if err != nil {
		return err
	}
	err = service.NewProfileTagService(l.ctx, l.db).CreateUserProfileTags(profileId, req.InterestTags, model.ProfileTagTypeInterest)
	if err != nil {
		return err
	}
	err = service.NewProfileTagService(l.ctx, l.db).CreateUserProfileTags(profileId, req.LoveExpectationTags, model.ProfileTagTypeLoveExpectation)
	if err != nil {
		return err
	}

	return service.NewProfileTagService(l.ctx, l.db).CreateUserProfileTags(profileId, req.LifeStyleTags, model.ProfileTagTypeLifeStyle)
}

// UpdateUserProfile
// @Description: 更新用户个人信息
// @since 2024-09-12 18:44:28
func (l *UserProfileLogic) UpdateUserProfile(req *request.UpdateProfileReq) error {
	if len(req.ExperienceTags)+len(req.InterestTags)+len(req.LoveExpectationTags)+len(req.LifeStyleTags) > 10 {
		return errors.New("标签数量不能大于10个")
	}
	profileId, err := service.NewUserProfileService(l.ctx, l.db).UpdateUserProfile(req)
	if err != nil {
		return err
	}
	err = service.NewProfileTagService(l.ctx, l.db).CreateUserProfileTags(profileId, req.ExperienceTags, model.ProfileTagTypeExperience)
	if err != nil {
		return err
	}
	err = service.NewProfileTagService(l.ctx, l.db).CreateUserProfileTags(profileId, req.InterestTags, model.ProfileTagTypeInterest)
	if err != nil {
		return err
	}
	err = service.NewProfileTagService(l.ctx, l.db).CreateUserProfileTags(profileId, req.LoveExpectationTags, model.ProfileTagTypeLoveExpectation)
	if err != nil {
		return err
	}
	return service.NewProfileTagService(l.ctx, l.db).CreateUserProfileTags(profileId, req.LifeStyleTags, model.ProfileTagTypeLifeStyle)
}

// UpdateProfileTag
// @Description: 更新用户标签
// @since 2024-09-12 18:44:28
func (l *UserProfileLogic) UpdateProfileTag(userId int, tags []string, tagType int) error {
	return service.NewUserProfileService(l.ctx, l.db).UpdateProfileTag(userId, tags, tagType)
}

// GetUserProfile
// @Description: 获取用户个人信息
// @since 2024-09-12 18:44:28
func (l *UserProfileLogic) GetUserProfile(userId int) (*response.UserProfileResp, error) {
	profile, err := service.NewUserProfileService(l.ctx, l.db).GetUserProfile(userId)
	if err != nil {
		return nil, err
	}
	images := []string{}
	if profile.Images != "" {
		err = json.Unmarshal([]byte(profile.Images), &images)
		if err != nil {
			return nil, err
		}
	}
	var locationIds []int
	if profile.LocationCityId != 0 {
		locationIds = append(locationIds, profile.LocationCityId)
	}
	if profile.HomeLocationCountryId != 0 {
		locationIds = append(locationIds, profile.HomeLocationCountryId)
	}
	if profile.HomeLocationStateId != 0 {
		locationIds = append(locationIds, profile.HomeLocationStateId)
	}
	if profile.HomeLocationCityId != 0 {
		locationIds = append(locationIds, profile.HomeLocationCityId)
	}
	if len(profile.FindLocationCityIds) != 0 {
		locationIds = append(locationIds, profile.FindLocationCityIds...)
	}
	locationMap, err := service.NewLocationService(l.ctx, l.db).GetMapByIds(locationIds)
	if err != nil {
		return nil, err
	}
	var locationCityInfo *response.LocationInfoItem
	if profile.LocationCityId != 0 {
		locationCityInfo = &response.LocationInfoItem{
			ID:   profile.LocationCityId,
			Name: locationMap[profile.LocationCityId].Name,
			Type: locationMap[profile.LocationCityId].Type,
		}
	}
	var homeLocationCountryInfo *response.LocationInfoItem
	if profile.HomeLocationCountryId != 0 {
		homeLocationCountryInfo = &response.LocationInfoItem{
			ID:   profile.HomeLocationCountryId,
			Name: locationMap[profile.HomeLocationCountryId].Name,
			Type: locationMap[profile.HomeLocationCountryId].Type,
		}
	}
	var homeLocationStateInfo *response.LocationInfoItem
	if profile.HomeLocationStateId != 0 {
		homeLocationStateInfo = &response.LocationInfoItem{
			ID:   profile.HomeLocationStateId,
			Name: locationMap[profile.HomeLocationStateId].Name,
			Type: locationMap[profile.HomeLocationStateId].Type,
		}
	}
	var homeLocationCityInfo *response.LocationInfoItem
	if profile.HomeLocationCityId != 0 {
		homeLocationCityInfo = &response.LocationInfoItem{
			ID:   profile.HomeLocationCityId,
			Name: locationMap[profile.HomeLocationCityId].Name,
			Type: locationMap[profile.HomeLocationCityId].Type,
		}
	}
	var findLocationCityInfo []*response.LocationInfoItem
	if len(profile.FindLocationCityIds) != 0 {
		for _, cityId := range profile.FindLocationCityIds {
			findLocationCityInfo = append(findLocationCityInfo, &response.LocationInfoItem{
				ID:   cityId,
				Name: locationMap[cityId].Name,
				Type: locationMap[cityId].Type,
			})
		}
	}
	var experienceTags []*response.ProfileTagItem
	var interestTags []*response.ProfileTagItem
	var loveExpectationTags []*response.ProfileTagItem
	var lifeStyleTags []*response.ProfileTagItem
	for _, tag := range profile.ProfileTags {
		switch tag.Type {
		case model.ProfileTagTypeExperience:
			experienceTags = append(experienceTags, &response.ProfileTagItem{
				Id:    tag.ID,
				Title: tag.Title,
			})
		case model.ProfileTagTypeInterest:
			interestTags = append(interestTags, &response.ProfileTagItem{
				Id:    tag.ID,
				Title: tag.Title,
			})
		case model.ProfileTagTypeLoveExpectation:
			loveExpectationTags = append(loveExpectationTags, &response.ProfileTagItem{
				Id:    tag.ID,
				Title: tag.Title,
			})
		case model.ProfileTagTypeLifeStyle:
			lifeStyleTags = append(lifeStyleTags, &response.ProfileTagItem{
				Id:    tag.ID,
				Title: tag.Title,
			})
		}
	}
	return &response.UserProfileResp{
		Nickname:                profile.Nickname,
		Gender:                  profile.Gender,
		Height:                  profile.Height,
		PersonalityType:         profile.PersonalityType,
		LocationCityInfo:        locationCityInfo,
		HomeLocationCountryInfo: homeLocationCountryInfo,
		HomeLocationStateInfo:   homeLocationStateInfo,
		HomeLocationCityInfo:    homeLocationCityInfo,
		FindLocationCityInfos:   findLocationCityInfo,
		BodyType:                profile.BodyType,
		FindGender:              profile.FindGender,
		School:                  profile.School,
		JobId:                   profile.JobId,
		JobName:                 profile.JobName,
		EducationLevel:          profile.EducationLevel,
		Birth:                   profile.Birth,
		IncomeType:              profile.IncomeType,
		IncomeDisplay:           profile.IncomeDisplay,
		IsStable:                profile.IsStable, // 是否有永住 1.是 2.否
		Email:                   profile.Email,
		Images:                  images,
		Intro:                   profile.Intro,
		LifeIntro:               profile.LifeIntro,           // 生活近况与家庭背景
		HobbyIntro:              profile.HobbyIntro,          // 性格与兴趣爱好
		LifeStyleIntro:          profile.LifeStyleIntro,      // 生活方式与习惯
		FindAgeMin:              profile.FindAgeMin,          // 寻找的年龄下限
		FindAgeMax:              profile.FindAgeMax,          // 寻找的年龄上限
		FindHeightMin:           profile.FindHeightMin,       // 寻找的身高下限
		FindHeightMax:           profile.FindHeightMax,       // 寻找的身高上限
		FindBodyTypes:           profile.FindBodyTypes,       // 寻找的体型列表
		FindEducationLevels:     profile.FindEducationLevels, // 寻找的学历列表 1.大学本科 2.硕士 3.博士 5.专科
		FindOtherIntro:          profile.FindOtherIntro,      // 寻找的其他介绍
		ExperienceTags:          experienceTags,              // 经历标签
		InterestTags:            interestTags,                // 兴趣标签
		LoveExpectationTags:     loveExpectationTags,         // 恋爱期待标签
		LifeStyleTags:           lifeStyleTags,               // 生活方式标签
		RequiredFields:          profile.RequiredFields(),    // 必填字段为空的字段列表
	}, nil
}

// ViewUserProfile
// @Description: 查看参赛嘉宾个人信息
// @since 2024-09-12 18:44:28
func (l *UserProfileLogic) ViewSignUpUserProfile(req request.ViewActivityProfileReq) (*response.UserProfileResp, error) {
	err := service.NewUserSignUpService(l.ctx, l.db).CheckUserSignUped(req.ActivityId, req.UserId, req.ViewUserId)
	if err != nil {
		l.AddError(err)
		return nil, err
	}
	return l.GetUserProfile(req.ViewUserId)
}

// GetAllJobConfig
// @Description: 获取所有职业配置
// @since 2024-09-12 18:44:28
func (l *UserProfileLogic) GetAllJobConfig() ([]*model.JobConfig, error) {
	return service.NewJobConfigService(l.ctx, l.db).GetAllOrderBySort()
}

// GetAllJobConfigByLanguage
// @Description: 获取所有职业配置（根据语言返回对应的字段）
// @since 2025-11-19
func (l *UserProfileLogic) GetAllJobConfigByLanguage(language int) ([]*response.JobConfigResp, error) {
	list, err := service.NewJobConfigService(l.ctx, l.db).GetAllOrderBySort()
	if err != nil {
		return nil, err
	}

	var respList []*response.JobConfigResp
	for _, jc := range list {
		name := jc.Name
		// 3 = 日语，使用日语名称
		if language == consts.I18nLanguageJaJp && jc.NameJp != "" {
			name = jc.NameJp
		}

		respList = append(respList, &response.JobConfigResp{
			ID:   jc.ID,
			Name: name,
			Icon: jc.Icon,
			Sort: jc.Sort,
		})
	}

	return respList, nil
}

// NewFakeUser
// @Description: 新建一个假用户
// @since 2024-09-12 18:44:28
func (l *UserProfileLogic) NewFakeUser() (int, error) {
	return service.NewUserService(l.ctx, l.db).NewFakeUser()
}
