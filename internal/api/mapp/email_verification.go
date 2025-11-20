package mapp

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	"ohayo/internal/logic/mapp/user"
	requestBase "ohayo/internal/request"
	request "ohayo/internal/request/mapp"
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

// SendBindVerifyCode godoc
// @Summary 发送邮箱绑定验证码
// @Description 发送邮箱绑定验证码到邮箱（语言通过x-language请求头传入）
// @Tags 用户相关接口/第三方绑定/邮箱
// @Accept json
// @Produce json
// @Param data body request.SendLoginVerifyCodeReq true "发送邮箱绑定验证码请求"
// @Success 200 {object} resp.Response{data=mapp.SendVerifyCodeResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/account/email/send_bind_code [post]
// @since 2025-11-20
func SendBindVerifyCode(ctx *gin.Context) {
	req := request.SendLoginVerifyCodeReq{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	// 从请求头获取语言
	headerReq, _ := ctx.Value("header").(request.HeaderManager)

	// 创建逻辑层
	emailLogic := user.NewEmailVerificationLogic(ctx, global.DB)
	respData := emailLogic.SendBindVerifyCode(req.Email, headerReq.Language)

	if emailLogic.HasError() {
		resp.FailWithMessage(ctx, emailLogic.Error.Error())
		return
	}

	resp.OkWithData(ctx, respData)
}

// BindEmail godoc
// @Summary 绑定邮箱
// @Description 验证邮箱验证码并绑定邮箱到当前账户
// @Tags 用户相关接口/第三方绑定/邮箱
// @Accept json
// @Produce json
// @Param data body request.VerifyAccountCodeReq true "绑定邮箱请求"
// @Success 200 {object} resp.Response{data=mapp.VerifyCodeResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/account/email/bind [post]
// @since 2025-11-20
func BindEmail(ctx *gin.Context) {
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
		respData := emailLogic.VerifyAndBindEmail(req)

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

// UnbindAccount godoc
// @Summary 解绑账户
// @Description 解绑指定类型的登录方式（邮箱/微信等，用户已登录无需验证码）
// @Tags 用户相关接口/第三方绑定
// @Accept json
// @Produce json
// @Param data body request.UnbindAccountReq true "解绑账户请求"
// @Success 200 {object} resp.Response{data=mapp.VerifyCodeResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/account/unbind [post]
// @since 2025-11-20
func UnbindAccount(ctx *gin.Context) {
	req := request.UnbindAccountReq{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	// 获取用户ID并注入到请求中
	req.UserId = request.GetUserId(ctx)

	// 开启事务
	err := global.DB.Transaction(func(tx *gorm.DB) error {
		emailLogic := user.NewEmailVerificationLogic(ctx, tx)
		respData := emailLogic.UnbindAccount(req)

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

// BindWeChat godoc
// @Summary 绑定微信
// @Description 通过微信授权码绑定微信账号到当前用户
// @Tags 用户相关接口/第三方绑定/微信
// @Accept json
// @Produce json
// @Param data body request.BindWeChatReq true "绑定微信请求"
// @Success 200 {object} resp.Response{data=mapp.VerifyCodeResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/account/wechat/bind [post]
// @since 2025-11-20
func BindWeChat(ctx *gin.Context) {
	req := request.BindWeChatReq{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	// 获取用户ID并注入到请求中
	req.UserId = request.GetUserId(ctx)

	// 开启事务
	err := global.DB.Transaction(func(tx *gorm.DB) error {
		wechatLogic := user.NewWeChatBindingLogic(ctx, tx)
		respData := wechatLogic.VerifyAndBindWeChat(req)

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
