package mapp

import (
	"strconv"

	cache "ohayo/internal/cache/common"
	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	logic "ohayo/internal/logic/mapp/activity"
	userProfileLogic "ohayo/internal/logic/mapp/user_profile"
	requestBase "ohayo/internal/request"
	request "ohayo/internal/request/mapp"
	response "ohayo/internal/response/mapp"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// PublicListActivity godoc
// @Summary 公开活动列表
// @Description 公开活动列表接口（无需登录）
// @Tags 活动/公开接口
// @Accept json
// @Produce json
// @Param data body request.ListActivityReq true "活动列表请求参数"
// @Success 200 {object} resp.Response{data=response.ListActivityResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /activity/public_list [post]
// @since 2024-11-24
func PublicListActivity(ctx *gin.Context) {
	var req request.ListActivityReq
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	req.UserId = 0 // 公开接口，无需登录，userId 设置为 0
	activityList, err := logic.NewActivityLogic(ctx, global.DB).ListActivity(&req)
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	resp.OkWithData(ctx, response.ListActivityResp{
		List: activityList,
	})
}

// ListActivity godoc
// @Summary 活动列表
// @Description 活动列表接口（需要登录）
// @Tags 活动
// @Accept json
// @Produce json
// @Param data body request.ListActivityReq true "活动列表请求参数"
// @Success 200 {object} resp.Response{data=response.ListActivityResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /activity/list [post]
// @since 2024-06-20 15:46:55
func ListActivity(ctx *gin.Context) {
	var req request.ListActivityReq
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	req.UserId = request.GetUserId(ctx)
	activityList, err := logic.NewActivityLogic(ctx, global.DB).ListActivity(&req)
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	resp.OkWithData(ctx, response.ListActivityResp{
		List: activityList,
	})
}

// PublicDetailActivity godoc
// @Summary 公开活动详情
// @Description 公开活动详情接口（无需登录）
// @Tags 活动/公开接口
// @Accept json
// @Produce json
// @Param data body request.DetailActivityReq true "活动详情请求参数"
// @Success 200 {object} resp.Response{data=response.DetailActivityResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /activity/public_detail [post]
// @since 2024-11-24
func PublicDetailActivity(ctx *gin.Context) {
	var req request.DetailActivityReq
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	activity, err := logic.NewActivityLogic(ctx, global.DB).DetailActivity(0, req.ActivityId) // 公开接口，userId 设置为 0
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	resp.OkWithData(ctx, response.DetailActivityResp{
		Item: activity,
	})
}

// DetailActivity godoc
// @Summary 活动详情
// @Description 活动详情接口（需要登录）
// @Tags 活动
// @Accept json
// @Produce json
// @Param data body request.DetailActivityReq true "活动详情请求参数"
// @Success 200 {object} resp.Response{data=response.DetailActivityResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /activity/detail [post]
// @since 2024-06-20 15:46:55
func DetailActivity(ctx *gin.Context) {
	var req request.DetailActivityReq
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	activity, err := logic.NewActivityLogic(ctx, global.DB).DetailActivity(request.GetUserId(ctx), req.ActivityId)
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	resp.OkWithData(ctx, response.DetailActivityResp{
		Item: activity,
	})
}

// SignUpActivity godoc
// @Summary 报名活动
// @Description 报名活动接口
// @Tags 活动
// @Accept json
// @Produce json
// @Param data body request.SignUpActivityReq true "报名活动请求参数"
// @Success 200 {object} resp.Response "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /activity/sign_up [post]
// @since 2024-06-20 15:46:55
func SignUpActivity(ctx *gin.Context) {
	var req request.SignUpActivityReq
	req.UserId = request.GetUserId(ctx)
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	// 加锁防止并发提交
	cache.NewUserSignUpCacheCache(ctx).GetUserSignUpLock(req.ActivityId)
	defer cache.NewUserSignUpCacheCache(ctx).DelUserSignUpLock(req.ActivityId)

	var prepayID string
	var err error
	err = global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		logic := logic.NewActivityLogic(ctx, tx)
		prepayID = logic.SignUpActivity(req)
		if logic.HasError() {
			return logic.Error
		}

		resp.OkWithData(ctx, response.SignUpActivityResp{
			PrepayID: prepayID,
		})
		return nil
	})

	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
}

// SignUpActivityOffline godoc
// @Summary 报名活动（线下支付）
// @Description 报名活动（线下支付）接口
// @Tags 活动
// @Accept json
// @Produce json
// @Param data body request.SignUpActivityReq true "报名活动请求参数"
// @Success 200 {object} resp.Response "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /activity/sign_up_offline [post]
// @since 2024-06-20 15:46:55
func SignUpActivityOffline(ctx *gin.Context) {
	var req request.SignUpActivityReq
	req.UserId = request.GetUserId(ctx)
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	// 加锁防止并发提交
	cache.NewUserSignUpCacheCache(ctx).GetUserSignUpLock(req.ActivityId)
	defer cache.NewUserSignUpCacheCache(ctx).DelUserSignUpLock(req.ActivityId)

	var err error
	err = global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		logic := logic.NewActivityLogic(ctx, tx)
		logic.SignUpActivityOffline(req)
		if logic.HasError() {
			return logic.Error
		}

		resp.Ok(ctx)
		return nil
	})

	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
}

// AvtivitySignUpInfo godoc
// @Summary 轮循-活动报名信息(报名人数)
// @Description 活动报名信息接口
// @Tags 活动
// @Accept json
// @Produce json
// @Success 200 {object} resp.Response{data=response.AvtivitySignUpInfoResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /activity/sign_up_info [get]
// @since 2024-06-20 15:46:55
func AvtivitySignUpInfo(ctx *gin.Context) {
	userId := request.GetUserId(ctx)
	activitySignUpInfo, err := logic.NewActivityLogic(ctx, global.DB).AvtivitySignUpInfo(userId)
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	resp.OkWithData(ctx, activitySignUpInfo)
}

// 查看活动嘉宾详情
// @Summary 查看活动嘉宾详情
// @Description 查看活动嘉宾详情接口
// @Tags 活动
// @Accept json
// @Produce json
// @Param data body request.ViewActivityProfileReq true "查看活动嘉宾详情请求参数"
// @Success 200 {object} resp.Response{data=response.UserProfileResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /activity/view_user_profile [post]
// @since 2024-06-20 15:46:55
func ViewActivityUserProfile(ctx *gin.Context) {
	var req request.ViewActivityProfileReq
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	req.UserId = request.GetUserId(ctx)
	logic := userProfileLogic.NewUserProfileLogic(ctx, global.DB)
	profile, err := logic.ViewSignUpUserProfile(req)
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	resp.OkWithData(ctx, profile)
}

// ActivityScanNotify godoc
// @Summary 轮询 - 活动扫码通知
// @Description 获取用户扫描活动二维码的状态
// @Tags 活动
// @Accept json
// @Produce json
// @Param id path int true "活动ID"
// @Success 200 {object} resp.Response{data=response.ActivityScanNotifyResp} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /activity/{id}/scan/notify [post]
// @since 2024-11-17 18:00:00
func ActivityScanNotify(ctx *gin.Context) {
	activityIdStr := ctx.Param("id")
	activityId := 0
	if activityIdStr != "" {
		// 转换活动ID
		if id, err := strconv.Atoi(activityIdStr); err == nil {
			activityId = id
		}
	}

	if activityId == 0 {
		resp.FailWithMessage(ctx, "活动ID不能为空")
		return
	}

	userId := request.GetUserId(ctx)
	status, err := logic.NewActivityLogic(ctx, global.DB).GetActivityScanStatus(activityId, userId)
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	resp.OkWithData(ctx, response.ActivityScanNotifyResp{
		Status: status,
	})
}
