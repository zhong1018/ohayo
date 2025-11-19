package mapp

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	"ohayo/internal/logic/mapp/user"
	requestBase "ohayo/internal/request"
	request "ohayo/internal/request/mapp"
	response "ohayo/internal/response/mapp"
)

// SendLoginVerifyCode godoc
// @Summary 发送登录验证码
// @Description 发送登录验证码到邮箱（语言通过x-language请求头传入）
// @Tags 用户认证/邮件验证
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response{data=mapp.SendVerifyCodeResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /auth/email/send_login_code [post]
// @since 2025-11-18
func SendLoginVerifyCode(ctx *gin.Context) {
	req := request.SendLoginVerifyCodeReq{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	// 从请求头获取语言
	headerReq, _ := ctx.Value("header").(request.HeaderManager)

	// 创建逻辑层
	emailLogic := user.NewEmailVerificationLogic(ctx, global.DB)
	respData := emailLogic.SendLoginVerifyCode(req.Email, headerReq.Language)

	if emailLogic.HasError() {
		resp.FailWithMessage(ctx, emailLogic.Error.Error())
		return
	}

	resp.OkWithData(ctx, respData)
}

// VerifyLoginCode godoc
// @Summary 验证登录验证码
// @Description 验证登录验证码，成功后返回登录Token
// @Tags 用户认证/邮件验证
// @Accept json
// @Produce json
// @Param data body request.VerifyLoginCodeReq true "验证登录验证码请求"
// @Success 200 {object} resp.Response{data=mapp.VerifyCodeResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /auth/email/verify_login_code [post]
// @since 2025-11-18
func VerifyLoginCode(ctx *gin.Context) {
	req := request.VerifyLoginCodeReq{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	headerReq, _ := ctx.Value("header").(request.HeaderManager)

	// 开启事务
	err := global.DB.Transaction(func(tx *gorm.DB) error {
		emailLogic := user.NewEmailVerificationLogic(ctx, tx)
		respData := emailLogic.VerifyLoginCode(headerReq, req)

		if emailLogic.HasError() {
			return emailLogic.Error
		}

		resp.OkWithData(ctx, respData)
		return nil
	})

	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
	}
}

// SendAccountVerifyCode godoc
// @Summary 发送账户验证码（绑定/解绑）
// @Description 发送账户验证码到邮箱（语言通过x-language请求头传入），支持邮箱绑定和解绑操作
// @Tags 用户相关接口/第三方绑定/邮箱
// @Accept json
// @Produce json
// @Param data body request.SendAccountVerifyCodeReq true "发送账户验证码请求"
// @Success 200 {object} resp.Response{data=mapp.SendVerifyCodeResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/account/send_verify_code [post]
// @since 2025-11-19
func SendAccountVerifyCode(ctx *gin.Context) {
	req := request.SendAccountVerifyCodeReq{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	// 从请求头获取语言
	headerReq, _ := ctx.Value("header").(request.HeaderManager)

	// 创建逻辑层
	emailLogic := user.NewEmailVerificationLogic(ctx, global.DB)
	var respData response.SendVerifyCodeResp

	// 获取用户ID
	userId := request.GetUserId(ctx)

	// 根据操作类型分发到不同的逻辑
	switch req.Operation {
	case "bind":
		respData = emailLogic.SendBindVerifyCode(req.Email, headerReq.Language)
	case "unbind":
		respData = emailLogic.SendUnbindVerifyCode(userId, req.Email, headerReq.Language)
	}

	if emailLogic.HasError() {
		resp.FailWithMessage(ctx, emailLogic.Error.Error())
		return
	}

	resp.OkWithData(ctx, respData)
}

// VerifyAccountCode godoc
// @Summary 验证账户验证码（绑定/解绑）
// @Description 验证账户验证码，根据操作类型绑定或解绑邮箱
// @Tags 用户相关接口/第三方绑定/邮箱
// @Accept json
// @Produce json
// @Param data body request.VerifyAccountCodeReq true "验证账户验证码请求"
// @Success 200 {object} resp.Response{data=mapp.VerifyCodeResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/account/verify_code [post]
// @since 2025-11-19
func VerifyAccountCode(ctx *gin.Context) {
	req := request.VerifyAccountCodeReq{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	// 获取用户ID并注入到请求中
	req.UserId = request.GetUserId(ctx)

	// 开启事务
	err := global.DB.Transaction(func(tx *gorm.DB) error {
		emailLogic := user.NewEmailVerificationLogic(ctx, tx)
		var respData response.VerifyCodeResp

		// 根据操作类型分发到不同的逻辑
		switch req.Operation {
		case "bind":
			respData = emailLogic.VerifyBindCode(req)
		case "unbind":
			respData = emailLogic.VerifyUnbindCode(req)
		}

		if emailLogic.HasError() {
			return emailLogic.Error
		}

		resp.OkWithData(ctx, respData)
		return nil
	})

	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
	}
}

// GetLoginWays godoc
// @Summary 获取用户绑定的登录方式列表
// @Description 获取用户绑定的所有登录方式，包括邮箱和第三方账号
// @Tags 用户相关接口/第三方绑定
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response{data=mapp.GetLoginWaysResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/account/login_way [get]
// @since 2025-11-18
func GetLoginWays(ctx *gin.Context) {
	// 获取用户ID
	userId := request.GetUserId(ctx)

	// 创建逻辑层
	emailLogic := user.NewEmailVerificationLogic(ctx, global.DB)
	respData := emailLogic.GetLoginWays(userId)

	if emailLogic.HasError() {
		resp.FailWithMessage(ctx, emailLogic.Error.Error())
		return
	}

	resp.OkWithData(ctx, respData)
}

// SendWeChatVerifyCode godoc
// @Summary 发送微信绑定/解绑验证码
// @Description 验证微信授权码，支持绑定和解绑操作
// @Tags 用户相关接口/第三方绑定/微信
// @Accept json
// @Produce json
// @Param data body request.SendWeChatVerifyCodeReq true "发送微信验证请求"
// @Success 200 {object} resp.Response{data=mapp.SendVerifyCodeResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/account/wechat/send_verify_code [post]
// @since 2025-11-19
func SendWeChatVerifyCode(ctx *gin.Context) {
	req := request.SendWeChatVerifyCodeReq{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	// 创建逻辑层
	wechatLogic := user.NewWeChatBindingLogic(ctx, global.DB)
	var respData response.SendVerifyCodeResp

	// 获取用户ID
	userId := request.GetUserId(ctx)
	req.UserId = userId

	// 根据操作类型分发到不同的逻辑
	switch req.Operation {
	case "bind":
		respData = wechatLogic.SendBindWeChatCode(req)
	case "unbind":
		respData = wechatLogic.SendUnbindWeChatCode(req)
	}

	if wechatLogic.HasError() {
		resp.FailWithMessage(ctx, wechatLogic.Error.Error())
		return
	}

	resp.OkWithData(ctx, respData)
}

// VerifyWeChatCode godoc
// @Summary 验证微信验证码（绑定/解绑）
// @Description 验证微信授权码，根据操作类型绑定或解绑微信账号
// @Tags 用户相关接口/第三方绑定/微信
// @Accept json
// @Produce json
// @Param data body request.VerifyWeChatCodeReq true "验证微信验证码请求"
// @Success 200 {object} resp.Response{data=mapp.VerifyCodeResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/account/wechat/verify_code [post]
// @since 2025-11-19
func VerifyWeChatCode(ctx *gin.Context) {
	req := request.VerifyWeChatCodeReq{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	// 获取用户ID并注入到请求中
	req.UserId = request.GetUserId(ctx)

	// 开启事务
	err := global.DB.Transaction(func(tx *gorm.DB) error {
		wechatLogic := user.NewWeChatBindingLogic(ctx, tx)
		var respData response.VerifyCodeResp

		// 根据操作类型分发到不同的逻辑
		switch req.Operation {
		case "bind":
			respData = wechatLogic.VerifyAndBindWeChat(req)
		case "unbind":
			respData = wechatLogic.VerifyAndUnbindWeChat(req)
		}

		if wechatLogic.HasError() {
			return wechatLogic.Error
		}

		resp.OkWithData(ctx, respData)
		return nil
	})

	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
	}
}
