package user

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"ohayo/internal/cache/common"
	"ohayo/internal/model"
	request "ohayo/internal/request/mapp"
	response "ohayo/internal/response/mapp"
	"ohayo/internal/service"
	"ohayo/pkg/wslogger"

	"github.com/gookit/config/v2"
)

// EmailVerificationLogic 邮件验证逻辑
type EmailVerificationLogic struct {
	BaseLogic
}

// NewEmailVerificationLogic 创建邮件验证逻辑实例
func NewEmailVerificationLogic(ctx context.Context, db *gorm.DB) *EmailVerificationLogic {
	return &EmailVerificationLogic{
		BaseLogic: BaseLogic{ctx: ctx, db: db},
	}
}

// SendLoginVerifyCode 发送登录验证码
// @Description: 发送登录验证码到邮箱
// @receiver l
// @param email 邮箱地址
// @param language 语言（cn/jp）
// @return resp 响应数据
// @since 2025-11-18
func (l *EmailVerificationLogic) SendLoginVerifyCode(email string, language int) (resp response.SendVerifyCodeResp) {
	// 创建邮件验证服务
	emailSvc := service.NewEmailVerificationService(l.ctx, l.db)

	// 发送验证码
	if err := emailSvc.SendVerifyCodeForLogin(email, language); err != nil {
		wslogger.Errorf("发送登录验证码失败: %v", err)
		l.AddError(err)
		return resp
	}

	resp.Message = "验证码已发送至邮箱"
	resp.Email = email

	return resp
}

// VerifyLoginCode 验证登录验证码
// @Description: 验证登录验证码，验证成功后返回登录Token
// @receiver l
// @param header 请求头
// @param req 请求参数
// @return resp 响应数据
// @since 2025-11-18
func (l *EmailVerificationLogic) VerifyLoginCode(header request.HeaderManager, req request.VerifyLoginCodeReq) (resp response.VerifyCodeResp) {
	// 创建邮件验证服务
	emailSvc := service.NewEmailVerificationService(l.ctx, l.db)

	// 验证验证码
	if err := emailSvc.VerifyCodeForLogin(req.Email, req.Code); err != nil {
		wslogger.Errorf("验证登录验证码失败: %v", err)
		l.AddError(err)
		return resp
	}

	// 创建或获取用户
	userSvc := service.NewUserService(l.ctx, l.db)
	user, err := userSvc.GetOrCreateUserByEmail(req.Email, header.IpCountry, header.Ip)
	if err != nil {
		wslogger.Errorf("获取或创建用户失败: %v", err)
		l.SetSysError(fmt.Errorf("系统错误，请稍后重试"))
		return resp
	}

	// 生成Token
	jwtSalt := config.String("token_jwt_salt.wx_mapp", "")
	authSvc := service.NewUserAuthService(l.ctx, l.db)
	token, err := authSvc.AuthJwtEncode(user.ID, true, jwtSalt)
	if err != nil {
		wslogger.Errorf("生成登录Token失败: %v", err)
		l.SetSysError(fmt.Errorf("生成登录Token失败，请稍后重试"))
		return resp
	}

	// 写入token缓存
	tokenCache := common.NewUserTokenCache(l.ctx)
	if err := tokenCache.SetToken(user.ID, common.UserTokenTypeMiniApp, token); err != nil {
		wslogger.Errorf("写入登录Token缓存失败: %v", err)
		l.SetSysError(errors.New("写入登录Token失败，请稍后重试"))
		return resp
	}

	resp.Token = token
	resp.UserId = user.ID

	return resp
}

// SendBindVerifyCode 发送邮箱绑定验证码
// @Description: 发送邮箱绑定验证码
// @receiver l
// @param email 邮箱地址
// @param language 语言（cn/jp）
// @return resp 响应数据
// @since 2025-11-18
func (l *EmailVerificationLogic) SendBindVerifyCode(email string, language int) (resp response.SendVerifyCodeResp) {
	// 创建邮件验证服务
	emailSvc := service.NewEmailVerificationService(l.ctx, l.db)

	// 发送验证码
	if err := emailSvc.SendVerifyCodeForBind(email, language); err != nil {
		wslogger.Errorf("发送邮箱绑定验证码失败: %v", err)
		l.AddError(err)
		return resp
	}

	resp.Message = "验证码已发送至邮箱"
	resp.Email = email

	return resp
}

// VerifyBindCode 验证邮箱绑定验证码
// @Description: 验证邮箱绑定验证码，验证成功后绑定邮箱到用户账号
// @receiver l
// @param req 请求参数
// @return resp 响应数据
// @since 2025-11-18
func (l *EmailVerificationLogic) VerifyBindCode(req request.VerifyAccountCodeReq) (resp response.VerifyCodeResp) {
	// 创建邮件验证服务
	emailSvc := service.NewEmailVerificationService(l.ctx, l.db)

	// 验证验证码
	if err := emailSvc.VerifyCodeForBind(req.Email, req.Code); err != nil {
		wslogger.Errorf("验证邮箱绑定验证码失败: %v", err)
		l.AddError(err)
		return resp
	}

	// 绑定邮箱到用户账号
	userLoginSvc := service.NewUserLoginWayService(l.ctx, l.db)
	if err := userLoginSvc.LinkUserLoginWay(req.UserId, model.LoginTypeEmail, req.Email, "", ""); err != nil {
		wslogger.Errorf("绑定邮箱到用户账号失败: %v", err)
		l.SetSysError(errors.New("绑定邮箱失败，请稍后重试"))
		return resp
	}

	resp.UserId = req.UserId

	return resp
}

// SendUnbindVerifyCode 发送邮箱解绑验证码
// @Description: 发送邮箱解绑验证码
// @receiver l
// @param userId 用户ID
// @param email 邮箱地址
// @param language 语言（cn/jp）
// @return resp 响应数据
// @since 2025-11-18
func (l *EmailVerificationLogic) SendUnbindVerifyCode(userId int, email string, language int) (resp response.SendVerifyCodeResp) {
	// 验证邮箱是否属于当前用户
	userLoginSvc := service.NewUserLoginWayService(l.ctx, l.db)
	loginWays, err := userLoginSvc.GetUserLoginWaysByUserId(userId)
	if err != nil {
		wslogger.Errorf("获取用户登录方式失败: %v", err)
		l.SetSysError(errors.New("系统错误，请稍后重试"))
		return resp
	}

	isOwner := false
	for _, lw := range loginWays {
		if lw.LoginType == model.LoginTypeEmail && lw.LoginName == email {
			isOwner = true
			break
		}
	}

	if !isOwner {
		l.AddError(errors.New("该邮箱未绑定到当前账号"))
		return resp
	}

	// 创建邮件验证服务
	emailSvc := service.NewEmailVerificationService(l.ctx, l.db)

	// 发送验证码
	if err := emailSvc.SendVerifyCodeForUnbind(email, language); err != nil {
		wslogger.Errorf("发送邮箱解绑验证码失败: %v", err)
		l.AddError(err)
		return resp
	}

	resp.Message = "验证码已发送至邮箱"
	resp.Email = email

	return resp
}

// VerifyUnbindCode 验证邮箱解绑验证码
// @Description: 验证邮箱解绑验证码，验证成功后解除邮箱绑定
// @receiver l
// @param req 请求参数
// @return resp 响应数据
// @since 2025-11-18
func (l *EmailVerificationLogic) VerifyUnbindCode(req request.VerifyAccountCodeReq) (resp response.VerifyCodeResp) {
	// 创建邮件验证服务
	emailSvc := service.NewEmailVerificationService(l.ctx, l.db)

	// 验证验证码
	if err := emailSvc.VerifyCodeForUnbind(req.Email, req.Code); err != nil {
		wslogger.Errorf("验证邮箱解绑验证码失败: %v", err)
		l.AddError(err)
		return resp
	}

	// 检查用户是否至少有其他登录方式
	userLoginSvc := service.NewUserLoginWayService(l.ctx, l.db)
	loginWays, err := userLoginSvc.GetUserLoginWaysByUserId(req.UserId)
	if err != nil {
		wslogger.Errorf("获取用户登录方式失败: %v", err)
		l.SetSysError(errors.New("系统错误，请稍后重试"))
		return resp
	}

	// 验证邮箱是否属于当前用户
	isOwner := false
	for _, lw := range loginWays {
		if lw.LoginType == model.LoginTypeEmail && lw.LoginName == req.Email {
			isOwner = true
			break
		}
	}

	if !isOwner {
		l.AddError(errors.New("该邮箱未绑定到当前账号"))
		return resp
	}

	// 检查是否只有邮箱绑定方式
	if len(loginWays) <= 1 {
		l.AddError(errors.New("至少绑定一种登录方式"))
		return resp
	}

	// 解除邮箱绑定
	if err := userLoginSvc.UnlinkUserLoginWay(req.UserId, model.LoginTypeEmail); err != nil {
		wslogger.Errorf("解除邮箱绑定失败: %v", err)
		l.SetSysError(errors.New("解除绑定失败，请稍后重试"))
		return resp
	}

	resp.UserId = req.UserId

	return resp
}

// GetLoginWays 获取用户绑定的登录方式列表
// @Description: 获取用户绑定的所有登录方式，包括邮箱和第三方账号
// @receiver l
// @param userId 用户ID
// @return resp 响应数据
// @since 2025-11-18
func (l *EmailVerificationLogic) GetLoginWays(userId int) (resp response.GetLoginWaysResp) {
	// 获取用户的所有登录方式
	userLoginSvc := service.NewUserLoginWayService(l.ctx, l.db)
	loginWays, err := userLoginSvc.GetUserLoginWaysByUserId(userId)
	if err != nil {
		wslogger.Errorf("获取用户登录方式失败: %v", err)
		l.SetSysError(errors.New("系统错误，请稍后重试"))
		return resp
	}

	// 转换为响应格式
	for _, lw := range loginWays {
		resp.LoginWays = append(resp.LoginWays, response.LoginWay{
			LoginType: lw.LoginType,
			LoginName: lw.LoginName,
		})
	}

	return resp
}
