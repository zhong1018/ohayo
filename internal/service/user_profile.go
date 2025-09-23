package service

import (
	"context"
	"encoding/json"
	"time"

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
	// todo 后续要加用户判断 提交过就不让提交了
	imageStr, err := json.Marshal(req.Images)
	if err != nil {
		return err
	}
	timeNow := int(time.Now().Unix())
	return s.db.Model(&model.UserProfile{}).Create(&model.UserProfile{
		UserId:         req.UserId,
		BirthYear:      req.BirthYear,
		BirthMonth:     req.BirthMonth,
		BirthDay:       req.BirthDay,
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
}
