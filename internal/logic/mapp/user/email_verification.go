package user

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"ohayo/internal/model"
	request "ohayo/internal/request/mapp"
	response "ohayo/internal/response/mapp"
	"ohayo/internal/service"
	"ohayo/pkg/wslogger"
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

// VerifyAndBindEmail 验证邮箱绑定验证码
// @Description: 验证邮箱绑定验证码，验证成功后绑定邮箱到用户账号
// @receiver l
// @param req 请求参数
// @return resp 响应数据
// @since 2025-11-18
func (l *EmailVerificationLogic) VerifyAndBindEmail(req request.VerifyAccountCodeReq) (resp response.VerifyCodeResp) {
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

// UnbindAccount 解绑账户（不需要验证码）
// @Description: 直接解绑指定类型的登录方式（用户已登录，无需验证码）
// @receiver l
// @param req 请求参数
// @return resp 响应数据
// @since 2025-11-20
func (l *EmailVerificationLogic) UnbindAccount(req request.UnbindAccountReq) (resp response.VerifyCodeResp) {
	// 检查用户是否至少有其他登录方式
	userLoginSvc := service.NewUserLoginWayService(l.ctx, l.db)
	loginWays, err := userLoginSvc.GetUserLoginWaysByUserId(req.UserId)
	if err != nil {
		wslogger.Errorf("获取用户登录方式失败: %v", err)
		l.SetSysError(errors.New("系统错误，请稍后重试"))
		return resp
	}

	// 验证该登录方式是否属于当前用户
	hasLoginWay := false
	for _, lw := range loginWays {
		if lw.LoginType == req.LoginType {
			hasLoginWay = true
			break
		}
	}

	if !hasLoginWay {
		l.AddError(errors.New("该登录方式未绑定"))
		return resp
	}

	// 检查是否至少有其他登录方式
	if len(loginWays) <= 1 {
		l.AddError(errors.New("至少绑定一种登录方式"))
		return resp
	}

	// 解除绑定
	if err := userLoginSvc.UnlinkUserLoginWay(req.UserId, req.LoginType); err != nil {
		wslogger.Errorf("解除绑定失败: %v", err)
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
