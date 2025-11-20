package user

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	cache "ohayo/internal/cache/common"
	"ohayo/internal/model"
	request "ohayo/internal/request/mapp"
	response "ohayo/internal/response/mapp"
	"ohayo/internal/service"

	"github.com/gookit/config/v2"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2024/5/23 17:23

// AuthLogic
// @Description:
type AuthLogic struct {
	BaseLogic
}

// NewAuthLogic
// @Description:
// @param db
// @return *AuthLogic
// @since 2024-05-23 18:03:32
func NewAuthLogic(ctx context.Context, db *gorm.DB) *AuthLogic {
	return &AuthLogic{BaseLogic{ctx: ctx, db: db}}
}

// Login
// @Description: 用户登录（支持多种登录方式：微信、邮箱验证码等）
// @receiver l
// @param header
// @param loginInfo
// @return loginResp
// @since 2024-06-19 19:50:17
func (l *AuthLogic) Login(header request.HeaderManager, loginInfo request.LoginReq) (loginResp response.LoginResp) {
	var userID int
	var err error

	// 兼容旧版本：如果 Code 为空但 WxCode 不为空，使用 WxCode
	if loginInfo.Code == "" && loginInfo.WxCode != "" {
		loginInfo.Code = loginInfo.WxCode
	}

	// 根据登录类型分发到不同的登录逻辑
	switch loginInfo.LoginType {
	case model.LoginTypeEmail:
		// 邮箱验证码登录
		userID, err = l.loginWithEmail(header, loginInfo)
	case model.LoginTypeWxMiniApp, model.LoginTypeWxWeb:
		// 微信登录
		userID, err = l.loginWithWeChat(header, loginInfo)
	default:
		l.AddError(errors.New("不支持的登录方式"))
		return loginResp
	}

	if err != nil {
		return loginResp
	}

	// 生成Token
	var jwtKey, tokenType string
	switch loginInfo.LoginType {
	case model.LoginTypeWxWeb:
		jwtKey = "token_jwt_salt.wx_web"
		tokenType = cache.UserTokenTypeWxWeb
	case model.LoginTypeWxMiniApp, model.LoginTypeEmail:
		jwtKey = "token_jwt_salt.wx_mapp"
		tokenType = cache.UserTokenTypeMiniApp
	}

	jwtSalt := config.String(jwtKey, "")
	token, err := service.NewUserAuthService(l.ctx, l.db).AuthJwtEncode(userID, true, jwtSalt)
	if err != nil {
		l.SetSysError(fmt.Errorf("生成用户Token失败: %s", err.Error()))
		return loginResp
	}

	// 写入token缓存
	err = cache.NewUserTokenCache(l.ctx).SetToken(userID, tokenType, token)
	if err != nil {
		l.SetSysError(errors.New(`写入用户Token失败`))
		return loginResp
	}

	// 组装返回数据
	loginResp.Token = token
	loginResp.UserId = userID

	return loginResp
}

// loginWithEmail 邮箱验证码登录
func (l *AuthLogic) loginWithEmail(header request.HeaderManager, loginInfo request.LoginReq) (int, error) {
	if loginInfo.Username == "" {
		l.AddError(errors.New("邮箱不能为空"))
		return 0, errors.New("邮箱不能为空")
	}

	if loginInfo.Code == "" {
		l.AddError(errors.New("验证码不能为空"))
		return 0, errors.New("验证码不能为空")
	}

	// 验证验证码
	emailSvc := service.NewEmailVerificationService(l.ctx, l.db)
	if err := emailSvc.VerifyCodeForLogin(loginInfo.Username, loginInfo.Code); err != nil {
		l.AddError(err)
		return 0, err
	}

	// 创建或获取用户
	userSvc := service.NewUserService(l.ctx, l.db)
	user, err := userSvc.GetOrCreateUserByEmail(loginInfo.Username, header.IpCountry, header.Ip)
	if err != nil {
		l.SetSysError(fmt.Errorf("系统错误，请稍后重试"))
		return 0, err
	}

	return user.ID, nil
}

// loginWithWeChat 微信登录
func (l *AuthLogic) loginWithWeChat(header request.HeaderManager, loginInfo request.LoginReq) (int, error) {
	if loginInfo.Code == "" {
		l.AddError(errors.New("微信授权码不能为空"))
		return 0, errors.New("微信授权码不能为空")
	}

	userAuthService := service.NewUserAuthService(l.ctx, l.db)

	loginArgs := service.UserLoginArgs{
		IpCountry:  header.IpCountry,
		Ip:         header.Ip,
		DeviceUDID: loginInfo.Code,
		LoginType:  loginInfo.LoginType,
		WxCode:     loginInfo.Code,
		ClientType: header.ClientType,
		UserAgent:  header.UserAgent,
	}

	userInfo, _, isSysErr, err := userAuthService.UserLogin(loginArgs)
	if err != nil {
		if isSysErr {
			l.SetSysError(err)
		} else {
			l.AddError(err)
		}
		return 0, err
	}

	return userInfo.ID, nil
}

// Logout
// @Description: 退出登录
// @receiver l
// @param userId
// @since 2024-06-20 15:45:25
func (l *AuthLogic) Logout(userId int) {
	// 删除redisToken
	_ = cache.NewUserTokenCache(l.ctx).DeleteToken(userId, cache.UserTokenTypeApp)
}

func (l *AuthLogic) GetOAuthUrl() string {
	userAuthService := service.NewUserAuthService(l.ctx, l.db)

	return userAuthService.GetWxAuthUrl()
}
