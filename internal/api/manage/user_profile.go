package manage

import (
	"ohayo/internal/common/resp"
	"ohayo/internal/request/manage"

	"github.com/gin-gonic/gin"
)

// UserProfileList
// @Summary 获取用户个人信息列表
// @Description 获取用户个人信息列表
// @Tags 用户个人信息
// @Accept json
// @Produce json
// @Param data body manage.UserProfileListReq true "获取用户个人信息列表请求参数"
// @Success 200 {object} resp.Response{data=manage.UserProfileListResp} "成功"
// @Failure 400 {object} resp.Response "失败"
// @Router /user_profile/list [post]
// @since 2024-11-28 21:57:16
func UserProfileList(ctx *gin.Context) {
	var req manage.UserProfileListReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
}

// UserProfileDetail
// @Summary 获取用户个人信息详情
// @Description 获取用户个人信息详情
// @Tags 用户个人信息
// @Accept json
// @Produce json
// @Param data body manage.UserProfileDetailReq true "获取用户个人信息详情请求参数"
// @Success 200 {object} resp.Response{data=manage.UserProfileDetailResp} "成功"
// @Failure 400 {object} resp.Response "失败"
// @Router /user_profile/detail [post]
// @since 2024-11-28 21:57:16
func UserProfileDetail(ctx *gin.Context) {
	var req manage.UserProfileDetailReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
}

// UserProfileUpdate
// @Summary 更新用户个人信息
// @Description 更新用户个人信息
// @Tags 用户个人信息
// @Accept json
// @Produce json
// @Param data body manage.UserProfileUpdateReq true "更新用户个人信息请求参数"
// @Success 200 {object} resp.Response "成功"
// @Failure 400 {object} resp.Response "失败"
// @Router /user_profile/update [post]
// @since 2024-11-28 21:57:16
func UserProfileUpdate(ctx *gin.Context) {
	var req manage.UserProfileUpdateReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
}
