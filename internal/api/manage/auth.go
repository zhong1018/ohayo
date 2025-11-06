package manage

import (
	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	"ohayo/internal/logic/manage/admin"
	requestBase "ohayo/internal/request"
	request "ohayo/internal/request/manage"

	"github.com/gin-gonic/gin"
)

// Login
// @Summary 管理员登录
// @Description 管理员账号登录接口
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body request.LoginReq true "登录请求参数"
// @Success 200 {object} resp.Response{data=manage.LoginResp} "成功"
// @Failure 400 {object} resp.Response "失败"
// @Router /manage/auth/login [post]
// @since 2024-10-28 14:20:25
func Login(ctx *gin.Context) {
	req := request.LoginReq{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	headerReq, _ := ctx.Value("header").(request.HeaderManager)
	authLogic := admin.NewAuthLogic(ctx, global.DB)

	token := authLogic.Login(headerReq, &req)
	if authLogic.HasError() {
		resp.FailWithMessage(ctx, authLogic.Error.Error())
		return
	}

	ctx.Set(`admin_id`, token.Id)

	resp.OkWithData(ctx, token)
}

// Logout
// @Summary 退出登录
// @Description 管理员退出登录接口
// @Tags 认证
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} resp.Response "成功"
// @Failure 400 {object} resp.Response "失败"
// @Router /manage/auth/logout [post]
// @since 2024-10-28 14:20:25
func Logout(ctx *gin.Context) {
	authLogic := admin.NewAuthLogic(ctx, global.DB)
	authLogic.Logout(request.GetAdminId(ctx))
	if authLogic.HasError() {
		resp.FailWithMessage(ctx, authLogic.Error.Error())
		return
	}

	resp.Ok(ctx)
}

// Register
// @Summary 管理员注册
// @Description 管理员账号注册接口
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body request.RegisterReq true "注册请求参数"
// @Success 200 {object} resp.Response{data=manage.RegisterResp} "成功"
// @Failure 400 {object} resp.Response "失败"
// @Router /manage/auth/register [post]
// @since 2025-04-10 10:10:12
func Register(ctx *gin.Context) {
	req := request.RegisterReq{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	headerReq, _ := ctx.Value("header").(request.HeaderManager)
	authLogic := admin.NewAuthLogic(ctx, global.DB)

	registerResp := authLogic.Register(headerReq, &req)
	if authLogic.HasError() {
		resp.FailWithMessage(ctx, authLogic.Error.Error())
		return
	}

	resp.OkWithData(ctx, registerResp)
}
