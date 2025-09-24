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
func (s *UserProfileService) SubmitUserProfile(req *request.SubmitProfileReq) error {
	user, err := NewUserService(s.ctx, s.db).GetUserById(req.UserId)
	if err != nil {
		return err
	}
	if user.IsSubmitProfile == _const.Yes {
		return errors.New("个人信息已提交 请勿重复提交")
	}
	// todo 后续要加用户判断 提交过就不让提交了
	imageStr, err := json.Marshal(req.Images)
	if err != nil {
		return err
	}
	timeNow := int(time.Now().Unix())
	err = s.db.Model(&model.UserProfile{}).Create(&model.UserProfile{
		UserID:         req.UserId,
		Birth:          req.Birth,
		Nickname:       req.Nickname,
		Images:         string(imageStr),
		Remark:         req.Remark,
		EducationLevel: req.EducationLevel,
		Gender:         req.Gender,
		FindGender:     req.FindGender,
		School:         req.School,
		JobType:        req.JobType,
		IncomeType:     req.IncomeType,
		Phone:          req.Phone,
		CreateTime:     timeNow,
		UpdateTime:     timeNow,
	}).Error
	if err != nil {
		return err
	}

	return s.db.Model(&model.User{}).Where("id = ?", req.UserId).Update("is_submit_profile", _const.Yes).Error
}
