package user

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"ohayo/internal/model"
	request "ohayo/internal/request/mapp"
	response "ohayo/internal/response/mapp"
	"ohayo/internal/service"
	"ohayo/pkg/wslogger"
)

// WeChatBindingLogic 微信绑定逻辑
type WeChatBindingLogic struct {
	BaseLogic
}

// NewWeChatBindingLogic 创建微信绑定逻辑实例
func NewWeChatBindingLogic(ctx context.Context, db *gorm.DB) *WeChatBindingLogic {
	return &WeChatBindingLogic{
		BaseLogic: BaseLogic{ctx: ctx, db: db},
	}
}

// SendBindWeChatCode 发送微信绑定代码验证
// @Description: 验证微信授权码并准备绑定
// @receiver l
// @param req 请求参数
// @return resp 响应数据
// @since 2025-11-19
func (l *WeChatBindingLogic) SendBindWeChatCode(req request.SendWeChatVerifyCodeReq) (resp response.SendVerifyCodeResp) {
	// 创建第三方用户服务
	thirdUserSvc, err := service.NewThirdUserService(l.ctx)
	if err != nil {
		wslogger.Errorf("初始化第三方用户服务失败: %v", err)
		l.SetSysError(fmt.Errorf("系统错误，请稍后重试"))
		return resp
	}

	var thirdUid string

	// 根据登录类型获取WeChat OpenID
	switch req.LoginType {
	case model.LoginTypeWxMiniApp:
		// 小程序OAuth流程
		sessionResp, err := thirdUserSvc.Code2SessionMini(req.Code)
		if err != nil {
			wslogger.Errorf("微信小程序Code2Session失败: %v", err)
			l.AddError(errors.New("微信授权失败"))
			return resp
		}
		thirdUid = sessionResp.OpenID

	case model.LoginTypeWxWeb:
		// 服务号OAuth流程
		tokenResp, err := thirdUserSvc.IssetWxToken(req.Code)
		if err != nil {
			wslogger.Errorf("微信服务号获取Token失败: %v", err)
			l.AddError(errors.New("微信授权失败"))
			return resp
		}
		thirdUid = tokenResp.OpenID

	default:
		l.AddError(errors.New("不支持的登录类型"))
		return resp
	}

	if thirdUid == "" {
		l.AddError(errors.New("微信授权失败"))
		return resp
	}

	// 检查该WeChat账号是否已被其他用户绑定
	userLoginSvc := service.NewUserLoginWayService(l.ctx, l.db)
	existingLoginWay, err := userLoginSvc.Get(&service.UserLoginWaySearchParam{
		ThirdUID:  thirdUid,
		LoginType: req.LoginType,
	})
	if err != nil && err != gorm.ErrRecordNotFound {
		wslogger.Errorf("查询WeChat绑定失败: %v", err)
		l.SetSysError(errors.New("系统错误，请稍后重试"))
		return resp
	}

	if existingLoginWay != nil && existingLoginWay.ID > 0 {
		l.AddError(errors.New("该微信账号已有绑定账号"))
		return resp
	}

	resp.Message = "微信授权成功"
	resp.ThirdUID = thirdUid

	return resp
}

// VerifyAndBindWeChat 验证并绑定微信账号
// @Description: 验证微信授权码并将WeChat账号绑定到当前用户
// @receiver l
// @param req 请求参数
// @return resp 响应数据
// @since 2025-11-19
func (l *WeChatBindingLogic) VerifyAndBindWeChat(req request.VerifyWeChatCodeReq) (resp response.VerifyCodeResp) {
	// 创建第三方用户服务
	thirdUserSvc, err := service.NewThirdUserService(l.ctx)
	if err != nil {
		wslogger.Errorf("初始化第三方用户服务失败: %v", err)
		l.SetSysError(fmt.Errorf("系统错误，请稍后重试"))
		return resp
	}

	var thirdUid, loginName string

	// 根据登录类型获取WeChat信息
	switch req.LoginType {
	case model.LoginTypeWxMiniApp:
		// 小程序OAuth流程
		sessionResp, err := thirdUserSvc.Code2SessionMini(req.Code)
		if err != nil {
			wslogger.Errorf("微信小程序Code2Session失败: %v", err)
			l.AddError(errors.New("微信授权失败"))
			return resp
		}

		// 获取小程序用户信息
		userInfo, err := thirdUserSvc.GetMiniUserByOpenID(sessionResp.OpenID)
		if err != nil {
			wslogger.Errorf("获取微信小程序用户信息失败: %v", err)
			l.AddError(errors.New("微信授权失败"))
			return resp
		}

		thirdUid = userInfo.UserId
		loginName = userInfo.LoginName

	case model.LoginTypeWxWeb:
		// 服务号OAuth流程
		tokenResp, err := thirdUserSvc.IssetWxToken(req.Code)
		if err != nil {
			wslogger.Errorf("微信服务号获取Token失败: %v", err)
			l.AddError(errors.New("微信授权失败"))
			return resp
		}

		// 获取服务号用户信息
		userInfo, err := thirdUserSvc.GetWxUserByToken(tokenResp.AccessToken, tokenResp.OpenID)
		if err != nil {
			wslogger.Errorf("获取微信服务号用户信息失败: %v", err)
			l.AddError(errors.New("微信授权失败"))
			return resp
		}

		thirdUid = userInfo.UserId
		loginName = userInfo.LoginName

	default:
		l.AddError(errors.New("不支持的登录类型"))
		return resp
	}

	if thirdUid == "" {
		l.AddError(errors.New("微信授权失败"))
		return resp
	}

	// 检查该WeChat账号是否已被其他用户绑定
	userLoginSvc := service.NewUserLoginWayService(l.ctx, l.db)
	existingLoginWay, err := userLoginSvc.Get(&service.UserLoginWaySearchParam{
		ThirdUID:  thirdUid,
		LoginType: req.LoginType,
	})
	if err != nil && err != gorm.ErrRecordNotFound {
		wslogger.Errorf("查询WeChat绑定失败: %v", err)
		l.SetSysError(errors.New("系统错误，请稍后重试"))
		return resp
	}

	if existingLoginWay != nil && existingLoginWay.ID > 0 {
		l.AddError(errors.New("该微信账号已有绑定账号"))
		return resp
	}

	// 绑定微信账号到用户
	if err := userLoginSvc.LinkUserLoginWay(req.UserId, req.LoginType, loginName, "", thirdUid); err != nil {
		wslogger.Errorf("绑定微信账号失败: %v", err)
		l.SetSysError(errors.New("绑定微信账号失败，请稍后重试"))
		return resp
	}

	resp.UserId = req.UserId

	return resp
}

// SendUnbindWeChatCode 发送微信解绑代码验证
// @Description: 验证用户拥有该微信绑定并准备解绑
// @receiver l
// @param req 请求参数
// @return resp 响应数据
// @since 2025-11-19
func (l *WeChatBindingLogic) SendUnbindWeChatCode(req request.SendWeChatVerifyCodeReq) (resp response.SendVerifyCodeResp) {
	// 创建第三方用户服务
	thirdUserSvc, err := service.NewThirdUserService(l.ctx)
	if err != nil {
		wslogger.Errorf("初始化第三方用户服务失败: %v", err)
		l.SetSysError(fmt.Errorf("系统错误，请稍后重试"))
		return resp
	}

	var thirdUid string

	// 根据登录类型获取WeChat OpenID
	switch req.LoginType {
	case model.LoginTypeWxMiniApp:
		// 小程序OAuth流程
		sessionResp, err := thirdUserSvc.Code2SessionMini(req.Code)
		if err != nil {
			wslogger.Errorf("微信小程序Code2Session失败: %v", err)
			l.AddError(errors.New("微信授权失败"))
			return resp
		}
		thirdUid = sessionResp.OpenID

	case model.LoginTypeWxWeb:
		// 服务号OAuth流程
		tokenResp, err := thirdUserSvc.IssetWxToken(req.Code)
		if err != nil {
			wslogger.Errorf("微信服务号获取Token失败: %v", err)
			l.AddError(errors.New("微信授权失败"))
			return resp
		}
		thirdUid = tokenResp.OpenID

	default:
		l.AddError(errors.New("不支持的登录类型"))
		return resp
	}

	if thirdUid == "" {
		l.AddError(errors.New("微信授权失败"))
		return resp
	}

	// 验证该WeChat账号是否属于当前用户
	userLoginSvc := service.NewUserLoginWayService(l.ctx, l.db)
	loginWays, err := userLoginSvc.GetUserLoginWaysByUserId(req.UserId)
	if err != nil {
		wslogger.Errorf("获取用户登录方式失败: %v", err)
		l.SetSysError(errors.New("系统错误，请稍后重试"))
		return resp
	}

	// 查找是否存在该WeChat绑定
	isOwner := false
	for _, lw := range loginWays {
		if lw.LoginType == req.LoginType && lw.ThirdUID == thirdUid {
			isOwner = true
			break
		}
	}

	if !isOwner {
		l.AddError(errors.New("该微信账号未绑定到当前账户"))
		return resp
	}

	resp.Message = "微信授权成功"
	resp.ThirdUID = thirdUid

	return resp
}

// VerifyAndUnbindWeChat 验证并解绑微信账号
// @Description: 验证微信授权码并解除WeChat账号绑定
// @receiver l
// @param req 请求参数
// @return resp 响应数据
// @since 2025-11-19
func (l *WeChatBindingLogic) VerifyAndUnbindWeChat(req request.VerifyWeChatCodeReq) (resp response.VerifyCodeResp) {
	// 创建第三方用户服务
	thirdUserSvc, err := service.NewThirdUserService(l.ctx)
	if err != nil {
		wslogger.Errorf("初始化第三方用户服务失败: %v", err)
		l.SetSysError(fmt.Errorf("系统错误，请稍后重试"))
		return resp
	}

	var thirdUid string

	// 根据登录类型获取WeChat OpenID
	switch req.LoginType {
	case model.LoginTypeWxMiniApp:
		// 小程序OAuth流程
		sessionResp, err := thirdUserSvc.Code2SessionMini(req.Code)
		if err != nil {
			wslogger.Errorf("微信小程序Code2Session失败: %v", err)
			l.AddError(errors.New("微信授权失败"))
			return resp
		}
		thirdUid = sessionResp.OpenID

	case model.LoginTypeWxWeb:
		// 服务号OAuth流程
		tokenResp, err := thirdUserSvc.IssetWxToken(req.Code)
		if err != nil {
			wslogger.Errorf("微信服务号获取Token失败: %v", err)
			l.AddError(errors.New("微信授权失败"))
			return resp
		}
		thirdUid = tokenResp.OpenID

	default:
		l.AddError(errors.New("不支持的登录类型"))
		return resp
	}

	if thirdUid == "" {
		l.AddError(errors.New("微信授权失败"))
		return resp
	}

	// 获取用户的所有登录方式
	userLoginSvc := service.NewUserLoginWayService(l.ctx, l.db)
	loginWays, err := userLoginSvc.GetUserLoginWaysByUserId(req.UserId)
	if err != nil {
		wslogger.Errorf("获取用户登录方式失败: %v", err)
		l.SetSysError(errors.New("系统错误，请稍后重试"))
		return resp
	}

	// 验证该WeChat账号是否属于当前用户
	isOwner := false
	for _, lw := range loginWays {
		if lw.LoginType == req.LoginType && lw.ThirdUID == thirdUid {
			isOwner = true
			break
		}
	}

	if !isOwner {
		l.AddError(errors.New("该微信账号未绑定到当前账户"))
		return resp
	}

	// 检查是否至少有其他登录方式
	if len(loginWays) <= 1 {
		l.AddError(errors.New("至少绑定一种登录方式"))
		return resp
	}

	// 解除微信绑定
	if err := userLoginSvc.UnlinkUserLoginWay(req.UserId, req.LoginType); err != nil {
		wslogger.Errorf("解除微信绑定失败: %v", err)
		l.SetSysError(errors.New("解除绑定失败，请稍后重试"))
		return resp
	}

	resp.UserId = req.UserId

	return resp
}
