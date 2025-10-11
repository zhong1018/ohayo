package mapp

import (
	acLogic "ohayo/internal/logic/mapp/activity"
	logic "ohayo/internal/logic/mapp/user_profile"

	"gorm.io/gorm"

	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	requestBase "ohayo/internal/request"
	request "ohayo/internal/request/mapp"

	"github.com/gin-gonic/gin"
)

// 初始化假用户
// @Summary 初始化假用户
// @Description 初始化假用户
// @Tags Backend
// @Accept json
// @Produce json
// @Param data body request.FakeSubmitProfileReq true "初始化假用户请求参数"
// @Success 200 {object} resp.Response{data=string} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /backend/init_fake_user [post]
func InitFakeUser(ctx *gin.Context) {
	var req request.FakeSubmitProfileReq
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	err := global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		logic := logic.NewUserProfileLogic(ctx, tx)
		userId, err := logic.NewFakeUser()
		if err != nil {
			return err
		}
		err = logic.SubmitUserProfile(&request.SubmitProfileReq{
			Nickname:       req.Nickname,
			Gender:         req.Gender,
			FindGender:     req.FindGender,
			School:         req.School,
			JobId:          req.JobId,
			JobName:        req.JobName,
			EducationLevel: req.EducationLevel,
			Birth:          req.Birth,
			IncomeType:     req.IncomeType,
			Email:          req.Email,
			Images:         req.Images,
			Remark:         req.Remark,
			UserId:         userId,
		})
		if err != nil {
			return err
		}
		err = logic.UpdateProfileTag(userId, req.Tags)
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

// 虚拟用户报名活动
// @Summary 虚拟用户报名活动
// @Description 虚拟用户报名活动
// @Tags Backend
// @Accept json
// @Produce json
// @Param data body request.FakerSignUpActivityReq true "虚拟用户报名活动请求参数"
// @Success 200 {object} resp.Response{data=string} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /backend/fake_sign_up_activity [post]
func FakerSignUpActivity(ctx *gin.Context) {
	var req request.FakerSignUpActivityReq
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	var err error
	err = global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		logic := acLogic.NewActivityLogic(ctx, tx)
		logic.FakerSignUpActivity(req)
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
