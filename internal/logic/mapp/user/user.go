package user

import (
	"context"

	_const "ohayo/internal/common/consts"
	"ohayo/internal/model"

	"gorm.io/gorm"

	response "ohayo/internal/response/mapp"
	"ohayo/internal/service"
)

// @Title:
// @UserProfileor: MingQun Zhang
// @Date: 2024/5/23 17:23

// UserLogic
// @Description:
type UserLogic struct {
	BaseLogic
}

// NewUserLogic
// @Description:
// @param db
// @return *UserLogic
// @since 2024-05-23 18:03:32
func NewUserLogic(ctx context.Context, db *gorm.DB) *UserLogic {
	return &UserLogic{BaseLogic{ctx: ctx, db: db}}
}

// DeactivateUser
// @Description: 注销用户
// @since 2024-09-12 18:44:28
func (l *UserLogic) DeactivateUser(userId int) error {
	return service.NewUserService(l.ctx, l.db).DeactivateUser(userId)
}

// UnDeactivateUser
// @Description: 恢复用户
// @since 2024-09-12 18:44:28
func (l *UserLogic) UnDeactivateUser(userId int) error {
	return service.NewUserService(l.ctx, l.db).UnDeactivateUser(userId)
}

// GetUserInfo
// @Description: 获取用户信息
// @since 2024-09-12 18:44:28
func (l *UserLogic) GetUserInfo(userId int) (*response.UserInfoResp, error) {
	userInfo, err := service.NewUserService(l.ctx, l.db).GetUserById(userId)
	if err != nil {
		return nil, err
	}
	submitType := model.UserSubmitTypeNotSubmit
	if userInfo.IsSubmitProfile == _const.Yes {
		userProfile, err := service.NewUserProfileService(l.ctx, l.db).GetUserProfile(userId)
		if err != nil {
			return nil, err
		}
		if len(userProfile.RequiredFields()) == 0 {
			submitType = model.UserSubmitTypeComplete
		} else {
			submitType = model.UserSubmitTypeIncomplete
		}
	}
	return &response.UserInfoResp{
		UserId:          userInfo.ID,
		Status:          userInfo.Status,
		DeactivateTime:  userInfo.DeactivateTime,
		Name:            userInfo.Name,
		IsSubmitProfile: userInfo.IsSubmitProfile,
		SubmitType:      submitType,
		CreateTime:      userInfo.CreateTime,
	}, nil
}
