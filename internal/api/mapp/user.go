package mapp

import (
	"gorm.io/gorm"

	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	logicActivity "ohayo/internal/logic/mapp/activity"
	logicUser "ohayo/internal/logic/mapp/user"
	logic "ohayo/internal/logic/mapp/user_profile"
	requestBase "ohayo/internal/request"
	request "ohayo/internal/request/mapp"

	"github.com/gin-gonic/gin"
)

// SubmitUserProfile godoc
// @Summary 提交个人资料信息
// @Description 提交用户个人资料信息接口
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

// GetUserProfile godoc
// @Summary 获取用户个人资料信息
// @Description 获取用户个人资料信息接口
// @Tags 用户相关接口
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response{data=mapp.UserProfileResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/get_user_profile [get]
// @since 2024-06-20 15:46:55
func GetUserProfile(ctx *gin.Context) {
	userId := request.GetUserId(ctx)
	logic := logic.NewUserProfileLogic(ctx, global.DB)
	profile, err := logic.GetUserProfile(userId)
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	resp.OkWithData(ctx, profile)
}

// UpdateUserProfile godoc
// @Summary 更新用户个人资料信息
// @Description 更新用户个人资料信息接口
// @Tags 用户相关接口
// @Accept json
// @Produce json
// @Param data body mapp.UpdateProfileReq true "更新个人信息请求参数"
// @Success 200 {object} resp.Response "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/update_profile [post]
// @since 2024-06-20 15:46:55
func UpdateUserProfile(ctx *gin.Context) {
	var req request.UpdateProfileReq
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	req.UserId = request.GetUserId(ctx)

	err := global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		logic := logic.NewUserProfileLogic(ctx, tx)
		err := logic.UpdateUserProfile(&req)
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

// GetAllJobConfig godoc
// @Summary 获取所有职业配置
// @Description 获取所有职业配置（根据x-language请求头返回对应语言的名称）
// @Tags 用户相关接口
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response{data=[]response.JobConfigResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/job_config [get]
// @since 2024-09-12 18:44:28
func GetAllJobConfig(ctx *gin.Context) {
	// 获取请求头中的语言信息
	headerReq, _ := ctx.Value("header").(request.HeaderManager)
	language := headerReq.Language

	logic := logic.NewUserProfileLogic(ctx, global.DB)
	list, err := logic.GetAllJobConfigByLanguage(language)
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	resp.OkWithData(ctx, list)
}

// 注销用户 godoc
// @Summary 注销用户
// @Description 注销用户接口
// @Tags 用户相关接口
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/deactivate [get]
// @since 2024-09-12 18:44:28
func DeactivateUser(ctx *gin.Context) {
	err := global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		logic := logicUser.NewUserLogic(ctx, tx)
		err := logic.DeactivateUser(request.GetUserId(ctx))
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

// UnDeactivateUser godoc
// @Summary 取消注销用户
// @Description 取消注销用户接口
// @Tags 用户相关接口
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/undeactivate [get]
// @since 2024-09-12 18:44:28
func UnDeactivateUser(ctx *gin.Context) {
	err := global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		logic := logicUser.NewUserLogic(ctx, tx)
		err := logic.UnDeactivateUser(request.GetUserId(ctx))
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

// GetUserInfo godoc
// @Summary 获取用户信息
// @Description 获取用户信息接口
// @Tags 用户相关接口
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response{data=mapp.UserInfoResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/info [get]
// @since 2024-09-12 18:44:28
func UserInfo(ctx *gin.Context) {
	logic := logicUser.NewUserLogic(ctx, global.DB)
	userInfo, err := logic.GetUserInfo(request.GetUserId(ctx))
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	resp.OkWithData(ctx, userInfo)
}

// MyActivityList godoc
// @Summary 我的活动列表
// @Description 获取用户报名的活动列表，分为即将举办和往期两个tab
// @Tags 用户相关接口
// @Accept json
// @Produce json
// @Param data body request.MyActivityListReq true "我的活动列表请求参数"
// @Success 200 {object} resp.Response{data=mapp.MyActivityListResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /user/activity [post]
// @since 2024-11-17 18:00:00
func MyActivityList(ctx *gin.Context) {
	var req request.MyActivityListReq
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	userId := request.GetUserId(ctx)
	activityList, err := logicActivity.NewActivityLogic(ctx, global.DB).MyActivityList(userId, &req)
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	resp.OkWithData(ctx, activityList)
}
