package user_profile

import (
	"context"

	"gorm.io/gorm"

	"ohayo/internal/model"
	request "ohayo/internal/request/mapp"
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
	return service.NewUserProfileService(l.ctx, l.db).SubmitUserProfile(req)
}

// UpdateProfileTag
// @Description: 更新用户标签
// @since 2024-09-12 18:44:28
func (l *UserProfileLogic) UpdateProfileTag(userId int, tags []string) error {
	return service.NewUserProfileService(l.ctx, l.db).UpdateProfileTag(userId, tags)
}


// GetAllJobConfig
// @Description: 获取所有职业配置
// @since 2024-09-12 18:44:28
func (l *UserProfileLogic) GetAllJobConfig() ([]*model.JobConfig, error) {
	return service.NewJobConfigService(l.ctx, l.db).GetAllOrderBySort()
}

// NewFakeUser
// @Description: 新建一个假用户
// @since 2024-09-12 18:44:28
func (l *UserProfileLogic) NewFakeUser() (int, error) {
	return service.NewUserService(l.ctx, l.db).NewFakeUser()
}
