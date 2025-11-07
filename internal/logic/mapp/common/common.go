package user_profile

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"ohayo/internal/model"
	request "ohayo/internal/request/mapp"
	response "ohayo/internal/response/mapp"
	"ohayo/internal/service"
	"ohayo/pkg/aws"
)

// CommonLogic
// @Description:
// @since 2025-05-06 10:24:59
type CommonLogic struct {
	BaseLogic
}

// NewCommonLogic
// @Description: 创建 CommonLogic
// @param ctx
// @param db
// @return *CommonLogic
// @since 2025-05-06 10:24:50
func NewCommonLogic(ctx context.Context, db *gorm.DB) *CommonLogic {
	return &CommonLogic{BaseLogic{ctx: ctx, db: db}}
}

func (l *CommonLogic) UploadPresignedUrl(req request.UploadPresignedUrlRequest) *response.UploadPresignedUrlResponse {
	preSignedUrl, endpointUrl, err := aws.GetR2Instance().UploadPresignedUrl(req.FileExt, req.UploadScene)
	if err != nil {
		l.AddError(err)
		return nil
	}
	return &response.UploadPresignedUrlResponse{
		PreSignedUrl: preSignedUrl,
		EndpointUrl:  endpointUrl,
	}
}

// GetLocationInfo
// @Description: 获取位置信息
// @param req
// @return *response.LocationInfoResp
// @since 2025-06-03 11:03:34
func (l *CommonLogic) GetLocationInfo(parentID int) *response.LocationInfoResp {
	list, err := service.NewLocationService(l.ctx, l.db).GetLocationByParentID(parentID)
	if err != nil {
		l.AddError(err)
		return nil
	}
	var respList []*response.LocationInfoItem
	for _, item := range list {
		respList = append(respList, &response.LocationInfoItem{
			ID:   item.ID,
			Name: item.Name,
			Type: item.Type,
		})
	}
	return &response.LocationInfoResp{
		ParentID: parentID,
		List:     respList,
	}
}

// GetTagList
// @Description: 获取标签列表
// @return *response.TagConfigResp
// @since 2025-06-03 11:03:34
func (l *CommonLogic) GetTagList() *response.TagConfigResp {
	tagConfigs, err := service.NewProfileTagService(l.ctx, l.db).GetTagByTypes([]int{
		model.ProfileTagTypeExperience, model.ProfileTagTypeInterest, model.ProfileTagTypeLoveExpectation, model.ProfileTagTypeLifeStyle})
	if err != nil {
		l.AddError(err)
		return nil
	}
	var respTagConfig response.TagConfigResp
	for _, tag := range tagConfigs {
		switch tag.Type {
		case model.ProfileTagTypeExperience:
			respTagConfig.ExperienceTags = append(respTagConfig.ExperienceTags, &response.ProfileTagItem{
				Id:    tag.ID,
				Title: tag.Title,
			})
		case model.ProfileTagTypeInterest:
			respTagConfig.InterestTags = append(respTagConfig.InterestTags, &response.ProfileTagItem{
				Id:    tag.ID,
				Title: tag.Title,
			})
		case model.ProfileTagTypeLoveExpectation:
			respTagConfig.LoveExpectationTags = append(respTagConfig.LoveExpectationTags, &response.ProfileTagItem{
				Id:    tag.ID,
				Title: tag.Title,
			})
		case model.ProfileTagTypeLifeStyle:
			respTagConfig.LifeStyleTags = append(respTagConfig.LifeStyleTags, &response.ProfileTagItem{
				Id:    tag.ID,
				Title: tag.Title,
			})
		}
	}
	return &respTagConfig
}

// InitTagList
// @Description: 初始化标签列表
// @param req
// @since 2025-06-03 11:03:34
func (l *CommonLogic) InitTagList(req request.InitTagListReq) []int {
	var tagIds []int
	if len(req.ExperienceTags) == 0 || len(req.InterestTags) == 0 || len(req.LoveExpectationTags) == 0 || len(req.LifeStyleTags) == 0 {
		l.AddError(errors.New("标签列表不能为空"))
		return tagIds
	}
	expTagIds, err := service.NewProfileTagService(l.ctx, l.db).FindOrCreateTag(req.ExperienceTags, model.ProfileTagTypeExperience)
	if err != nil {
		l.AddError(err)
		return tagIds
	}
	tagIds = append(tagIds, expTagIds...)
	intTagIds, err := service.NewProfileTagService(l.ctx, l.db).FindOrCreateTag(req.InterestTags, model.ProfileTagTypeInterest)
	if err != nil {
		l.AddError(err)
		return tagIds
	}
	tagIds = append(tagIds, intTagIds...)
	loveExpTagIds, err := service.NewProfileTagService(l.ctx, l.db).FindOrCreateTag(req.LoveExpectationTags, model.ProfileTagTypeLoveExpectation)
	if err != nil {
		l.AddError(err)
		return tagIds
	}
	tagIds = append(tagIds, loveExpTagIds...)
	lifStyleTagIds, err := service.NewProfileTagService(l.ctx, l.db).FindOrCreateTag(req.LifeStyleTags, model.ProfileTagTypeLifeStyle)
	if err != nil {
		l.AddError(err)
		return tagIds
	}
	tagIds = append(tagIds, lifStyleTagIds...)

	return tagIds
}

// InitLocationAbbr
// @Description: 初始化位置缩写
// @since 2025-06-03 11:03:34
func (l *CommonLogic) InitLocationAbbr() error {
	return service.NewLocationService(l.ctx, l.db).InitLocationAbbr()
}
