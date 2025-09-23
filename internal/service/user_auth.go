package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"ohayo/internal/request"

	"ohayo/internal/model"
	"ohayo/pkg/jwt_encryption"
	"ohayo/pkg/utils"
	"ohayo/pkg/wslogger"

	"github.com/golang-jwt/jwt/v4"
	"github.com/golang-module/carbon/v2"
	"gorm.io/gorm"
)

// UserAuthSearchParam 查询参数
type UserAuthSearchParam struct {
	ID int

	// 排序支持
	SortBy  string // 字段名
	SortAsc bool   // 是否升序

	// 分页支持
	Page *request.PageReq
}

// UserAuthService 用户认证服务
type UserAuthService struct {
	BaseService
}

// NewUserAuthService 创建新的用户认证服务实例
func NewUserAuthService(ctx context.Context, db *gorm.DB) *UserAuthService {
	return &UserAuthService{BaseService{db: db, ctx: ctx}}
}

// getDbByFilter 根据查询条件构建db
func (s *UserAuthService) getDbByFilter(param *UserAuthSearchParam) *gorm.DB {
	db := s.db.Model(&model.User{})

	if param.Page != nil {
		db = db.Scopes(model.SetPage(*param.Page))
	}

	if param.ID > 0 {
		db = db.Where("id = ?", param.ID)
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

// AuthJwtValid
// @Description: jwt解密校验
// @receiver s 用户认证服务实例
// @param tokenString JWT令牌字符串
// @param salt 盐值
// @return int64 解析出的用户ID
// @return bool 是否是登录用户
// @return error 错误信息
// @since 2025-05-07 16:26:52
func (s *UserAuthService) AuthJwtValid(tokenString, salt string) (int, bool, error) {
	authMap, err := jwt_encryption.JwtDecode(tokenString, salt)
	if err != nil {
		return 0, false, err
	}

	userId, _ := strconv.Atoi(utils.Strval(authMap[`user_id`]))
	isLoginUser, _ := strconv.ParseBool(utils.Strval(authMap[`is_login_user`]))

	return userId, isLoginUser, nil
}

// AuthJwtEncode
// @Description: JWT加密
// @receiver s 用户认证服务实例
// @param userId 用户ID
// @param isLoginUser 是否是登录用户
// @param salt 盐值
// @return string 加密后的JWT令牌
// @return error 错误信息
// @since 2025-05-07 16:26:54
func (s *UserAuthService) AuthJwtEncode(userId int, isLoginUser bool, salt string) (string, error) {
	return jwt_encryption.JwtEncode(jwt.MapClaims{
		`user_id`:       userId,
		`is_login_user`: isLoginUser,
		`time`:          carbon.Now(carbon.UTC).Timestamp(),
	}, salt)
}

// UserLoginArgs
// @Description: 用户登录参数
// @since 2024-11-21 20:09:23
type UserLoginArgs struct {
	AppPackageName  string
	AppVersion      string
	AppId           int
	IpCountry       string
	Ip              string
	DeviceUDID      string
	LoginType       int
	ThirdToken      string
	LineCode        string
	LineRedirectUri string
	WxCode          string
	ClientType      int
	UserAgent       string
	DeviceModel     string
	InstallTime     int
}

// UserLogin
// @Description: 用户登录
// @receiver s 用户认证服务实例
// @param loginArgs 登录参数
// @return *model.User 返回用户信息
// @return bool 是否系统错误
// @return error 错误信息
// @since 2024-11-21 20:03:26
func (s *UserAuthService) UserLogin(loginArgs UserLoginArgs) (userInfo *model.User, isNewUser, isSysErr bool, err error) {
	loginType := loginArgs.LoginType
	thirdToken := loginArgs.ThirdToken

	thirdUserService, err := NewThirdUserService(s.ctx)
	if err != nil {
		return userInfo, isNewUser, true, errors.New(fmt.Sprintf(`初始化第三方用户失败: %s`, err.Error()))
	}

	var thirdUid string
	thirdUser := &ThirdUserInfo{}

	if loginType == model.LoginTypeWxMiniApp {
		// 使用微信小程序code进行登录
		if loginArgs.WxCode == "" {
			return userInfo, isNewUser, true, errors.New("微信小程序code不能为空")
		}

		// 通过code获取session信息
		sessionResp, err := thirdUserService.Code2SessionMini(loginArgs.WxCode)
		if err != nil {
			return userInfo, isNewUser, true, err
		}

		// 获取第三方用户信息
		thirdUser, err = thirdUserService.GetMiniUserByOpenID(sessionResp.OpenID)
		if err != nil {
			return userInfo, isNewUser, true, err
		}

		thirdUid = thirdUser.UserId
		// 微信服务号登录
	} else if loginType == model.LoginTypeWxWeb {
		// 如果有授权码先颁布令牌
		if loginArgs.WxCode != "" {
			thirdToken, err = thirdUserService.IssetWxToken(loginArgs.WxCode)
			if err != nil {
				return userInfo, isNewUser, true, err
			}
		}

		// 获取第三方用户信息
		thirdUser, err = thirdUserService.GetWxUserByToken(thirdToken, "")
		if err != nil {
			return userInfo, isNewUser, true, err
		}

		thirdUid = thirdUser.UserId
	}

	userService := NewUserService(s.ctx, s.db)

	// 获取用户信息
	userInfo, err = userService.GetUserByThirdUid(thirdUid, loginType)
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
			loginArgs.ClientType,
		)
		if err != nil {
			return userInfo, isNewUser, true, errors.New(`注册用户写入数据失败`)
		}
	}

	// 判断用户是否被禁用
	if userInfo.Status != model.UserStatusNormal {
		return userInfo, isNewUser, false, errors.New(`账号已禁用`)
	}

	// 本次不为空的时候更新
	userAgent := userInfo.UserAgent
	if loginArgs.UserAgent != "" {
		userAgent = loginArgs.UserAgent
	}

	// 更新用户登录数据
	updateData := map[string]interface{}{
		"last_login_ip":   loginArgs.Ip,
		"last_login_time": utils.UnixTs(),
		"last_login_type": loginType,
		"user_agent":      userAgent,
	}
	err = userService.UpdateUserInfo(userInfo.ID, updateData)
	if err != nil {
		return userInfo, isNewUser, true, errors.New(`更新用户数据失败`)
	}

	return userInfo, isNewUser, false, nil
}

func (s *UserAuthService) GetWxAuthUrl() string {
	thirdUserService, err := NewThirdUserService(s.ctx)
	if err != nil {
		wslogger.Errorf("获取第三方用户服务失败: %s", err.Error())
		return ""
	}

	return thirdUserService.GetWxAuthUrl("")
}
