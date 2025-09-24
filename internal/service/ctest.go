package service

import (
	"context"
	"errors"
	"fmt"

	"ohayo/internal/model"
	"ohayo/pkg/utils"

	"gorm.io/gorm"
)

// CTestService 用户认证服务
type CTestService struct {
	BaseService
}

// NewCTestService 创建新的用户认证服务实例
func NewCTestService(ctx context.Context, db *gorm.DB) *CTestService {
	return &CTestService{BaseService{db: db, ctx: ctx}}
}

// CTestLogin
// @Description: 用户登录
// @receiver s CTest服务实例
// @param loginArgs 登录参数
// @return *model.User 返回用户信息
// @return bool 是否系统错误
// @return error 错误信息
// @since 2024-11-21 20:03:26
func (s *CTestService) CTestLogin(loginArgs UserLoginArgs) (userInfo *model.User, isNewUser, isSysErr bool, err error) {
	loginType := loginArgs.LoginType

	if err != nil {
		return userInfo, isNewUser, true, fmt.Errorf(`初始化第三方用户失败: %s`, err.Error())
	}

	thirdUser := &ThirdUserInfo{
		UserId: loginArgs.WxCode,
	}

	userService := NewUserService(s.ctx, s.db)

	// 获取用户信息
	userInfo, err = userService.GetUserByThirdUid(loginArgs.WxCode, loginType)
	if err != nil {
		return userInfo, isNewUser, true, err
	}

	// 找不到记录为新用户, 走注册流程
	if userInfo.ID == 0 {
		// 新增注册用户
		userInfo, isNewUser, err = userService.AddRegisterUser(
			loginArgs.IpCountry,
			loginArgs.Ip,
			loginArgs.DeviceUDID,
			thirdUser.DisplayName,
			thirdUser.AvatarUrl,
			thirdUser.LoginName,
			"",
			loginType,
			thirdUser.UserId,
		)
		if err != nil {
			return userInfo, isNewUser, true, errors.New(`注册用户写入数据失败`)
		}
	}

	// 判断用户是否被禁用
	if userInfo.Status != model.UserStatusNormal {
		return userInfo, isNewUser, false, errors.New(`账号已禁用`)
	}

	// 更新用户登录数据
	updateData := map[string]interface{}{
		"last_login_ip":   loginArgs.Ip,
		"last_login_time": utils.UnixTs(),
		"last_login_type": loginType,
	}
	err = userService.UpdateUserInfo(userInfo.ID, updateData)
	if err != nil {
		return userInfo, isNewUser, true, errors.New(`更新用户数据失败`)
	}

	return userInfo, isNewUser, false, nil
}
