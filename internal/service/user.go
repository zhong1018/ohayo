package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	_const "ohayo/internal/common/consts"
	"ohayo/internal/model"
	"ohayo/internal/request"
	"ohayo/pkg/utils"
	"ohayo/pkg/wslogger"

	"github.com/gofrs/uuid"
	"github.com/gookit/config/v2"
	"gorm.io/gorm"
)

// UserSearchParam 用户查询参数
type UserSearchParam struct {
	ID       int
	IdGt     int
	IDS      []int
	Status   int
	Udid     string
	UserType int
	Fields   []string

	Limit int

	// 分页支持
	PageReq *request.PageReq
	// 排序支持
	SortReq *request.SortReq
}

// UserService 用户服务
type UserService struct {
	BaseService
}

// NewUserService 创建新的用户服务实例
func NewUserService(ctx context.Context, db *gorm.DB) *UserService {
	return &UserService{BaseService: BaseService{db: db, ctx: ctx}}
}

// getDbByFilter 根据查询条件构建db
func (s *UserService) getDbByFilter(param *UserSearchParam) *gorm.DB {
	db := s.db.Model(&model.User{})

	if param.PageReq != nil {
		db = db.Scopes(model.SetPage(*param.PageReq))
	}

	if param.ID > 0 {
		db = db.Where("id = ?", param.ID)
	}

	if param.IdGt > 0 {
		db = db.Where("id > ?", param.IdGt)
	}

	if param.Status > 0 {
		db = db.Where("status = ?", param.Status)
	}

	if param.UserType > 0 {
		db = db.Where("user_type = ?", param.UserType)
	}

	if param.Udid != "" {
		db = db.Where("udid = ?", param.Udid)
	}

	if len(param.Fields) > 0 {
		db = db.Select(param.Fields)
	}

	if param.Limit > 0 {
		db = db.Limit(param.Limit)
	}

	if param.SortReq != nil && param.SortReq.Sort.Field != "" {
		db = db.Order(fmt.Sprintf("%s %s", param.SortReq.Sort.Field, param.SortReq.Sort.Type))
	}

	return db
}

// Get 获取用户
func (s *UserService) Get(param *UserSearchParam) (*model.User, error) {
	result := &model.User{}
	err := s.getDbByFilter(param).Limit(1).Find(result).Error
	if err != nil {
		return nil, err
	}

	return result, nil
}

// List 获取用户列表
func (s *UserService) List(param *UserSearchParam) ([]*model.User, error) {
	var results []*model.User
	db := s.getDbByFilter(param)
	err := db.Find(&results).Error
	if err != nil {
		return nil, err
	}
	return results, nil
}

// Create 创建用户
func (s *UserService) Create(userInfo *model.User) error {
	return s.db.Create(userInfo).Error
}

// Update 更新用户
func (s *UserService) Update(param *UserSearchParam, up map[string]interface{}) error {
	return s.getDbByFilter(param).Updates(up).Error
}

// UpdateUserInfo 更新用户信息
func (s *UserService) UpdateUserInfo(userID int, updateData map[string]interface{}) error {
	return s.db.Model(&model.User{}).
		Where("id = ?", userID).
		Updates(updateData).Error
}

// GetUserById
// @Description: 通过用户ID获取用户信息
// @receiver s
// @param userId
// @param field
// @return info
// @return err
// @since 2024-09-29 11:15:36
func (s *UserService) GetUserById(userId int, fields ...string) (*model.User, error) {
	userInfo, err := s.Get(&UserSearchParam{
		ID:     userId,
		Fields: fields,
	})

	if err != nil {
		return nil, err
	}

	if userInfo.ID == 0 {
		return nil, errors.New("用户不存在")
	}

	return userInfo, err
}

// GetUserByThirdUid 获取第三方用户信息
func (s *UserService) GetUserByThirdUid(thirdUid string, loginType int) (*model.User, error) {

	loginWay := &model.UserLoginWay{}

	err := s.db.Where("third_uid = ? and login_type = ?", thirdUid, loginType).Preload("User").Limit(1).Find(loginWay).Error

	return &loginWay.User, err
}

// GetGuest
//
//	@Description: 查询访客用户
//	@receiver s
//	@param appId
//	@param deviceUDID
//	@param field
//	@return info
//	@return err
//	@since 2024-10-25 16:02:35
func (s *UserService) GetGuest(deviceUDID string) (*model.User, error) {

	info, err := s.Get(&UserSearchParam{
		Udid:     deviceUDID,
		UserType: model.UserTypeGuest,
	})

	return info, err
}

// GetUserIsExist
// @Description: 获取用户是否存在
// @receiver s
// @param userId
// @return error
// @since 2025-07-21 11:39:43
func (s *UserService) GetUserIsExist(userId int) error {

	var count int64
	err := s.db.Model(&model.User{}).Where("id = ?", userId).Count(&count).Error
	if err != nil {
		return err
	}

	if count == 0 {
		return errors.New("用户不存在")
	}

	return nil
}

// upgradeGuestUser
// @Description: 升级游客账号
// @receiver s
// @param clientOs
// @param user
// @param countryId
// @param ip
// @param nickName
// @param avatar
// @param registerType
// @return *model.User
// @return error
// @since 2025-05-07 17:30:51
func (s *UserService) upgradeGuestUser(user *model.User, countryId int, ip, nickName, avatar string, registerType int) (*model.User, error) {

	if user.UserType != model.UserTypeGuest {
		return nil, errors.New("用户不为游客身份")
	}

	if nickName == "" {
		nickName = user.Name
	}

	nowTimestamp := utils.UnixTs()

	user.Name = nickName
	user.UserType = model.UserTypeRegister
	user.CountryID = countryId
	user.RegisterIP = ip
	user.RegisterTime = nowTimestamp
	user.RegisterType = registerType
	user.LastLoginIP = ""
	user.LastLoginTime = 0
	user.LastLoginType = 0
	user.DeactivateTime = 0
	user.UpdateTime = nowTimestamp

	err := s.db.Save(user).Error
	if err != nil {
		wslogger.Errorf("Error addNewUser save user:%v", err.Error())
		return nil, err
	}

	return user, nil
}

func (s *UserService) NewFakeUser() (int, error) {
	countryId := NewCommonCountryService(s.ctx, s.db).GetDefaultCountryId()
	udid := uuid.Must(uuid.NewV4()).String()
	user, err := s.addNewUser(countryId, "", udid, "", "", 0)
	if err != nil {
		return 0, err
	}
	// 更新用户为马甲用户
	err = s.UpdateUserInfo(user.ID, map[string]interface{}{
		"is_fake": _const.Yes,
	})
	if err != nil {
		return 0, err
	}

	return user.ID, nil
}

// addNewUser
// @Description: 新增新用户
// @receiver s
// @param countryId
// @param ip
// @param deviceUDID
// @param clientOs
// @param nickName
// @param avatar
// @param registerType
// @return *model.User
// @return error
// @since 2025-05-07 17:51:59
func (s *UserService) addNewUser(countryId int, ip, deviceUDID, nickName, avatar string, registerType int) (*model.User, error) {

	userType := model.UserTypeGuest
	if registerType != 0 {
		userType = model.UserTypeRegister
	}

	nowTimestamp := utils.UnixTs()

	userModel := model.User{
		Name:            nickName,
		Status:          model.UserStatusNormal,
		Udid:            deviceUDID,
		UserType:        userType,
		IsSubmitProfile: _const.No,
		CountryID:       countryId,
		RegisterIP:      ip,
		RegisterTime:    nowTimestamp,
		RegisterType:    registerType,
		IsFake:          _const.No,
		LastLoginIP:     "",
		LastLoginTime:   0,
		LastLoginType:   0,
		DeactivateTime:  0,
	}

	// 插入创建数据
	err := s.Create(&userModel)
	if err != nil {
		return nil, err
	}

	if nickName == "" {
		nickName = fmt.Sprintf("User%d", userModel.ID)
		userModel.Name = nickName
		err = s.db.Save(&userModel).Error
		if err != nil {
			return nil, err
		}
	}

	return &userModel, nil
}

// addUserAfter
// @Description: 新增用户后操作
// @receiver s
// @param userId
// @return error
// @since 2024-06-20 14:36:46
func (s *UserService) addUserAfter(userInfo *model.User) error {
	// 目前还没有需要处理的后续动作
	return nil
}

// uploadThirdAvatar
// @Description: 转存第三方用户头像
// @receiver s
// @param userId
// @param avatar
// @since 2024-06-19 17:50:47
func (s *UserService) uploadThirdAvatar(userId int, avatar string) {
	// TODO 上传头像到云存储
}

// AddRegisterUser 新增注册用户
func (s *UserService) AddRegisterUser(countryCode, ip, deviceUDID, nickName, avatar, loginName, loginPassword string, registerType int, thirdTokenUid string) (*model.User, bool, error) {

	var userId int
	var isNewUser bool
	var userInfo *model.User

	countryService := NewCommonCountryService(s.ctx, s.db)
	// 查询国家代码是否存在
	countryId, err := countryService.GetCountryIdByCode(countryCode)
	if err != nil {
		return userInfo, isNewUser, err
	}

	if countryId == 0 {
		countryId = countryService.GetDefaultCountryId()
	}

	// 查询是否有访客用户
	guestInfo, err := s.GetGuest(deviceUDID)
	if err != nil {
		return userInfo, isNewUser, err
	}

	// 如果有访客直接转成正式用户
	if guestInfo.ID != 0 {
		userInfo, err = s.upgradeGuestUser(guestInfo, countryId, ip, nickName, avatar, registerType)
		if err != nil {
			return userInfo, isNewUser, err
		}
	} else {
		userInfo, err = s.addNewUser(countryId, ip, deviceUDID, nickName, avatar, registerType)
		if err != nil {
			return userInfo, isNewUser, err
		}

		isNewUser = true
	}

	userId = userInfo.ID

	// 关联登录方式
	err = NewUserLoginWayService(s.ctx, s.db).LinkUserLoginWay(userId, registerType, loginName, loginPassword, thirdTokenUid)
	if err != nil {
		return userInfo, isNewUser, err
	}

	// 新增用户后操作
	if err = s.addUserAfter(userInfo); err != nil {
		return userInfo, isNewUser, err
	}

	// 上传第三方头像到云存储
	s.uploadThirdAvatar(userId, avatar)

	return userInfo, isNewUser, nil
}

// GetUserIdsByFilter
// @Description:
// @receiver s
// @param filter
// @return []int64
// @return error
// @since 2025-06-25 11:38:30
func (s *UserService) GetUserIdsByFilter(param *UserSearchParam) ([]int, error) {
	const pageSize = 5000
	var (
		lastId     int // 初始游标
		allUserIDs []int
	)

	param.Limit = pageSize
	param.SortReq = &request.SortReq{
		Sort: request.Sort{
			Field: "id",
			Type:  "asc",
		},
	}

	for {
		// 动态构建分页查询条件
		param.IdGt = lastId

		var pageResults []int
		err := s.getDbByFilter(param).Pluck("id", &pageResults).Error
		if err != nil {
			return nil, fmt.Errorf("query failed: %w", err)
		}

		if len(pageResults) == 0 {
			break // 无更多数据
		}

		// 收集结果并更新游标
		allUserIDs = append(allUserIDs, pageResults...)
		lastId = pageResults[len(pageResults)-1]

		wslogger.Debugf("Fetched %d users, lastId: %d", len(pageResults), lastId)
	}

	return allUserIDs, nil
}

// DeactivateUser
// @Description: 注销用户
// @receiver s
// @param userId
// @return error
// @since 2024-09-12 18:44:28
func (s *UserService) DeactivateUser(userId int) error {
	user, err := s.GetUserById(userId)
	if err != nil {
		return err
	}
	if user.DeactivateTime != 0 {
		return errors.New("用户已申请注销")
	}
	return s.Update(&UserSearchParam{ID: userId}, map[string]interface{}{
		"deactivate_time": utils.UnixTs() + config.Int("user_deactivate_time"),
	})
}

// UnDeactivateUser
// @Description: 取消注销用户
// @receiver s
// @param userId
// @return error
// @since 2024-09-12 18:44:28
func (s *UserService) UnDeactivateUser(userId int) error {
	user, err := s.GetUserById(userId)
	if err != nil {
		return err
	}
	if user.DeactivateTime == 0 {
		return errors.New("用户未申请注销")
	}
	return s.Update(&UserSearchParam{ID: userId}, map[string]interface{}{
		"deactivate_time": 0,
	})
}

// MakeUserDeactivate
// @Description: 正式注销用户
// @receiver s
// @param userId
// @return error
// @since 2024-09-12 18:44:28
func (s *UserService) MakeUserDeactivate(userId int) error {
	err := s.UpdateUserInfo(userId, map[string]interface{}{
		"status": model.UserStatusDeactivate,
	})
	if err != nil {
		return err
	}
	// 删除用户相关数据
	err = s.db.Where("id=?", userId).Delete(&model.User{}).Error
	if err != nil {
		return err
	}
	// 删除用户聊天角色
	err = s.db.Where("user_id=?", userId).Delete(&model.UserLoginWay{}).Error
	if err != nil {
		return err
	}
	// 删除用户个人信息
	err = s.db.Where("user_id=?", userId).Delete(&model.UserProfile{}).Error
	if err != nil {
		return err
	}
	// 删除用户报名记录
	err = s.db.Where("user_id=?", userId).Delete(&model.UserSignUp{}).Error
	if err != nil {
		return err
	}

	return nil
}

// GetOrCreateUserByEmail 根据邮箱获取或创建用户
// countryCode: 国家代码，从header中获取 (IpCountry)
// ip: 用户IP地址，从header中获取
func (s *UserService) GetOrCreateUserByEmail(email, countryCode, ip string) (*model.User, error) {
	// 先查找是否存在邮箱绑定的用户
	var loginWay model.UserLoginWay
	err := s.db.Where("login_type = ? AND login_name = ?", model.LoginTypeEmail, email).First(&loginWay).Error

	if err == nil {
		// 找到了邮箱绑定，查询用户
		user, err := s.Get(&UserSearchParam{ID: loginWay.UserID})
		if err != nil {
			return nil, err
		}
		if user.ID > 0 {
			return user, nil
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// 邮箱未绑定，使用AddRegisterUser创建新用户（保持与原注册流程一致）
	// registerType 设置为 LoginTypeEmail (6)
	// NickName: 用户名默认取邮箱@符号前面的内容
	// 生成唯一的UDID以防止与现有访客用户意外合并
	udid := uuid.Must(uuid.NewV4()).String()

	nickName := ""
	emailParts := strings.Split(email, "@")
	if len(emailParts) > 0 {
		nickName = emailParts[0]
	}

	user, _, err := s.AddRegisterUser(countryCode, ip, udid, nickName, "", email, "", model.LoginTypeEmail, "")
	if err != nil {
		return nil, err
	}

	return user, nil
}
