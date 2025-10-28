package mapp

import (
	acLogic "ohayo/internal/logic/mapp/activity"
	commonLogic "ohayo/internal/logic/mapp/common"
	"ohayo/internal/logic/mapp/ctest"
	logic "ohayo/internal/logic/mapp/user_profile"
	"path/filepath"
	"strings"

	"gorm.io/gorm"

	"ohayo/internal/common/global"
	"ohayo/internal/common/resp"
	"ohayo/internal/model"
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
// @Success 200 {object} resp.Response "成功"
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
		for _, item := range req.List {
			userId, err := logic.NewFakeUser()
			if err != nil {
				return err
			}
			err = logic.SubmitUserProfile(&request.SubmitProfileReq{
				Nickname:       item.Nickname,
				Gender:         item.Gender,
				FindGender:     item.FindGender,
				School:         item.School,
				JobId:          item.JobId,
				JobName:        item.JobName,
				EducationLevel: item.EducationLevel,
				Birth:          item.Birth,
				IncomeType:     item.IncomeType,
				Email:          item.Email,
				Images:         item.Images,
				Intro:          item.Intro,
				UserId:         userId,
			})
			if err != nil {
				return err
			}
			err = logic.UpdateProfileTag(userId, item.Tags, model.ProfileTagTypeGuestShow)
			if err != nil {
				return err
			}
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
// @Success 200 {object} resp.Response "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /backend/fake_sign_up_activity [post]
func FakerSignUpActivity(ctx *gin.Context) {
	var req request.FakerSignUpActivityReq
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	err := global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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

// 上传本地文件到r2
// @Summary 上传文件到R2存储
// @Description 通过multipart/form-data格式上传文件到Cloudflare R2存储
// @Tags Backend
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "上传的文件"
// @Param upload_scene formData string true "上传场景 1.用户个人信息图片 2.活动banner 3.职业配置icon"
// @Success 200 {object} resp.Response{data=string} "成功，返回HTTP状态码"
// @Failure 400 {object} resp.Response "请求错误"
// @Failure 500 {object} resp.Response "服务器内部错误"
// @Router /backend/upload_file_to_r2 [post]
func UploadFileToR2(ctx *gin.Context) {
	req := request.UploadFileToR2{}
	if err := requestBase.ShouldBindForm(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}

	// 获取上传的文件
	file, fileHeader, err := ctx.Request.FormFile("file")
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	defer file.Close()

	fileExt := strings.TrimPrefix(filepath.Ext(fileHeader.Filename), ".") // 设置内容类型

	statusCode, err := ctest.NewCTestLogic(ctx, global.DB).UploadFileToR2(file, fileExt, req.UploadScene)
	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	resp.OkWithData(ctx, statusCode)
}

// InitTagList
// @Summary 初始化标签列表
// @Description 初始化标签列表
// @Tags Backend
// @Accept json
// @Produce json
// @Param data body mapp.InitTagListReq true "初始化标签列表请求参数"
// @Success 200 {object} resp.Response{data=[]int} "成功"
// @Failure 400 {object} resp.Response "请求错误"
// @Router /backend/init_tag_list [post]
func InitTagList(ctx *gin.Context) {
	req := request.InitTagListReq{}
	if err := requestBase.ShouldBindJson(ctx, &req); err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
	err := global.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		logic := commonLogic.NewCommonLogic(ctx, tx)
		tagIds := logic.InitTagList(req)
		if logic.HasError() {
			return logic.Error
		}

		resp.OkWithData(ctx, tagIds)
		return nil
	})

	if err != nil {
		resp.FailWithMessage(ctx, err.Error())
		return
	}
}
