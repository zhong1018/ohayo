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
// @Description: 用户登录
// @receiver l
// @param header
// @param loginInfo
// @return loginResp
// @since 2024-06-19 19:50:17
func (l *AuthLogic) Login(header request.HeaderManager, loginInfo request.LoginReq) (loginResp response.LoginResp) {

	userAuthService := service.NewUserAuthService(l.ctx, l.db)

	loginArgs := service.UserLoginArgs{
		IpCountry: header.IpCountry,
		Ip:        header.Ip,
		// DeviceUDID: header.DeviceUDID,
		DeviceUDID: loginInfo.WxCode,
		LoginType:  loginInfo.LoginType,
		WxCode:     loginInfo.WxCode,
		ClientType: header.ClientType,
		UserAgent:  header.UserAgent,
	}

	userInfo, isNewUser, isSysErr, err := userAuthService.UserLogin(loginArgs)
	if err != nil {
		if isSysErr {
			l.SetSysError(err)
		} else {
			l.AddError(err)
		}

		return loginResp
	}

	userID := userInfo.ID
	var jwtKey, tokenType string
	switch loginArgs.LoginType {
	case model.LoginTypeWxWeb:
		jwtKey = "token_jwt_salt.wx_web"
		tokenType = cache.UserTokenTypeWxWeb
	case model.LoginTypeWxMiniApp:
		jwtKey = "token_jwt_salt.wx_mapp"
		tokenType = cache.UserTokenTypeMiniApp
	}

	// 生成Token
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
	loginResp.Name = userInfo.Name
	loginResp.IsSubmitProfile = userInfo.IsSubmitProfile
	loginResp.IsNew = isNewUser
	loginResp.CreateTime = userInfo.CreateTime

	return loginResp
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
