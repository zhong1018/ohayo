package service

import (
	"context"
	"ohayo/internal/model"
	"strings"

	"gorm.io/gorm"
)

// ProfileTagService 标签服务
type ProfileTagService struct {
	BaseService
}

// NewProfileTagService 创建新的标签服务实例
func NewProfileTagService(ctx context.Context, db *gorm.DB) *ProfileTagService {
	return &ProfileTagService{BaseService: BaseService{db: db, ctx: ctx}}
}

// FindOrCreateTag
// @Description: 获取或创建标签
// @receiver s
// @param ctx
// @param tags
// @return []*db_bean.Tag
// @return error
// @since 2025-04-22 13:45:16
func (s *ProfileTagService) FindOrCreateTag(tags []string, tagType int) ([]*model.ProfileTag, error) {
	var tagList []*model.ProfileTag

	for _, tagStr := range tags {
		tagStr = strings.TrimSpace(tagStr)

		tagInfo, err := s.TagByTitle(tagStr, tagType)
		if err != nil {
			return nil, err
		}

		// 标签不存在则创建
		if tagInfo.ID == 0 {
			tagInfo, err = s.CreateTag(tagStr, tagType)
			if err != nil {
				return nil, err
			}
		}

		tagList = append(tagList, tagInfo)
	}

	return tagList, nil
}

// CreateTag 创建标签
func (s *ProfileTagService) CreateTag(tagStr string, tagType int) (*model.ProfileTag, error) {
	tagInfo := &model.ProfileTag{
		Title: tagStr,
		Type:  tagType,
	}
	err := s.db.Create(tagInfo).Error
	if err != nil {
		return nil, err
	}
	return tagInfo, nil
}

// TagByTitle 根据标题获取标签
func (s *ProfileTagService) TagByTitle(tagStr string, tagType int) (*model.ProfileTag, error) {
	tagInfo := &model.ProfileTag{}
	err := s.db.Where("title = ? AND type = ?", tagStr, tagType).First(tagInfo).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return tagInfo, nil
		}
		return nil, err
	}
	return tagInfo, nil
}

// DeleteTagsByProfileId 删除用户配置文件关联的标签
func (s *ProfileTagService) DeleteTagsByProfileId(profileId int, tagIds []int) error {
	err := s.db.Unscoped().Where("profile_id = ? AND tag_id IN ?", profileId, tagIds).Delete(&model.UserProfileTags{}).Error
	if err != nil {
		return err
	}
	return nil
}

// CreateUserProfileTags 创建用户配置文件标签关联
func (s *ProfileTagService) CreateUserProfileTags(profileId int, tags []string, tagType int) error {
	tagItems, err := s.FindOrCreateTag(tags, tagType)
	if err != nil {
		return err
	}
	var tagIds []int
	for _, tagItem := range tagItems {
		tagIds = append(tagIds, tagItem.ID)
	}
	err = s.DeleteTagsByProfileId(profileId, tagIds)
	if err != nil {
		return err
	}
	var userProfileTags []*model.UserProfileTags
	for _, tagItem := range tagItems {
		userProfileTags = append(userProfileTags, &model.UserProfileTags{
			ProfileID: profileId,
			TagID:     tagItem.ID,
		})
	}
	err = s.db.Create(userProfileTags).Error
	if err != nil {
		return err
	}
	return nil
}
