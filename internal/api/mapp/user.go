package mapp

import (
	"gorm.io/gorm"

	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	"ohayo/internal/logic/mapp/user"
	logic "ohayo/internal/logic/mapp/user_profile"
	requestBase "ohayo/internal/request"
	request "ohayo/internal/request/mapp"

	"github.com/gin-gonic/gin"
)

// SubmitUserProfile godoc
// @Summary 提交个人信息
// @Description 提交用户个人信息接口
// @Tags 用户相关接口
// @Accept json
// @Produce json
// @Param data body mapp.SubmitProfileReq true "提交个人信息请求参数"
// @Success 200 {object} resp.Response "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/submit_profile [post]
// @since 2024-06-20 15:46:55
func SubmitUserProfile(ctx *gin.Context) {
	var req request.SubmitProfileReq
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	req.UserId = request.GetUserId(ctx)

	err := global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		logic := logic.NewUserProfileLogic(ctx, tx)
		err := logic.SubmitUserProfile(&req)
		if err != nil {
			return err
		}
		resp.Ok(ctx)
		return nil
	})

	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
}

// GetUserSignUpedActivityIds godoc
// @Summary 获取个人活动报过名的活动id列表
// @Description 获取个人活动报过名的活动id列表
// @Tags 用户相关接口
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response "成功"
// @Failure 400 {object} resp.Response{data=[]int} "请求错误"
// @Router /user/sign_uped_activity_ids [get]
// @since 2024-06-20 15:46:55
func GetUserSignUpedActivityIds(ctx *gin.Context) {
	logic := user.NewUserSignUpLogic(ctx, global.DB)
	idList := logic.GetUserSignUpedActivityIds(request.GetUserId(ctx))
	if logic.HasError() {
		resp.FailWithMessage(ctx, logic.Error.Error())
		return
	}
	resp.OkWithData(ctx, idList)
}

// GetAllJobConfig godoc
// @Summary 获取所有职业配置
// @Description 获取所有职业配置
// @Tags 用户相关接口
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response{data=[]model.JobConfig} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/job_config [get]
// @since 2024-09-12 18:44:28
func GetAllJobConfig(ctx *gin.Context) {
	logic := logic.NewUserProfileLogic(ctx, global.DB)
	list, err := logic.GetAllJobConfig()
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	resp.OkWithData(ctx, list)
}
