package service

import (
	"context"
	"fmt"

	"ohayo/internal/model"
	"ohayo/internal/request"
	"ohayo/pkg/crypter"
	"ohayo/pkg/utils"

	"gorm.io/gorm"
)

// UserLoginWaySearchParam 用户查询参数
type UserLoginWaySearchParam struct {
	ID        int
	IDS       []int
	ThirdUID  string
	LoginType int

	// 排序支持
	SortBy  string // 字段名
	SortAsc bool   // 是否升序

	// 分页支持
	Page *request.PageReq
}

// UserLoginWayService 用户服务
type UserLoginWayService struct {
	BaseService
}

// NewUserLoginWayService 创建新的用户服务实例
func NewUserLoginWayService(ctx context.Context, db *gorm.DB) *UserLoginWayService {
	return &UserLoginWayService{BaseService: BaseService{db: db, ctx: ctx}}
}

// getDbByFilter 根据查询条件构建db
func (s *UserLoginWayService) getDbByFilter(param *UserLoginWaySearchParam) *gorm.DB {
	db := s.db.Model(&model.UserLoginWay{})

	if param.Page != nil {
		db = db.Scopes(model.SetPage(*param.Page))
	}

	if param.ID > 0 {
		db = db.Where("id = ?", param.ID)
	}

	if param.ThirdUID != "" {
		db = db.Where("third_uid = ?", param.ThirdUID)
	}

	if param.LoginType > 0 {
		db = db.Where("login_type = ?", param.LoginType)
	}

	if param.SortBy != "" {
		order := "DESC"
		if param.SortAsc {
			order = "ASC"
		}
		db = db.Order(fmt.Sprintf("%s %s", param.SortBy, order))
	}

	return db
}

// Get 获取用户
func (s *UserLoginWayService) Get(param *UserLoginWaySearchParam) (*model.UserLoginWay, error) {
	result := &model.UserLoginWay{}
	err := s.getDbByFilter(param).Limit(1).Find(&result).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}

// List 获取用户列表
func (s *UserLoginWayService) List(param *UserLoginWaySearchParam) ([]*model.UserLoginWay, error) {
	var results []*model.UserLoginWay
	db := s.getDbByFilter(param)
	err := db.Find(&results).Error
	if err != nil {
		return nil, err
	}
	return results, nil
}

// LinkUserLoginWay
// @Description: 关联用户登录方式
// @receiver s
// @param ctx
// @param userId
// @param loginType
// @param loginName
// @param loginPassword
// @param thirdTokenUid
// @return error
// @since 2025-05-07 17:59:06
func (s *UserLoginWayService) LinkUserLoginWay(userId, loginType int, loginName, loginPassword, thirdTokenUid string) error {
	// 生成加密密码
	salt := utils.RandStr(6)
	password := crypter.Md5Hash(crypter.Md5Hash(loginPassword) + salt)

	userLoginWay := model.UserLoginWay{
		UserID:    userId,
		LoginType: loginType,
		LoginName: loginName,
		Password:  password,
		Salt:      salt,
		ThirdUID:  thirdTokenUid,
	}

	if err := s.db.Create(&userLoginWay).Error; err != nil {
		return err
	}

	return nil
}

// GetUserLoginWaysByUserId 获取用户的所有登录方式
func (s *UserLoginWayService) GetUserLoginWaysByUserId(userId int) ([]*model.UserLoginWay, error) {
	var results []*model.UserLoginWay
	err := s.db.Where("user_id = ?", userId).Find(&results).Error
	if err != nil {
		return nil, err
	}
	return results, nil
}

// UnlinkUserLoginWay 解除用户登录方式绑定
func (s *UserLoginWayService) UnlinkUserLoginWay(userId int, loginType int) error {
	return s.db.Where("user_id = ? AND login_type = ?", userId, loginType).Delete(&model.UserLoginWay{}).Error
}
