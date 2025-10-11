package model

import "gorm.io/plugin/soft_delete"

const TableNameUserProfileTags = "user_profile_tags"

// UserProfileTag mapped from table <user_profile_tags>
type UserProfileTags struct {
	ID                int                   `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`                                                          // 主键ID
	ProfileID         int                   `gorm:"column:profile_id;type:int;not null;index:idx_profile_id,priority:1" json:"profile_id"` // 配置文件ID
	TagID             int                   `gorm:"column:tag_id;type:int;not null" json:"tag_id"`                                                                       // 标签ID
	CreateTime        int                   `gorm:"column:create_time;type:int(11);not null;default 0;autoCreateTime" json:"-"`                                          // 创建时间
	UpdateTime        int                   `gorm:"column:update_time;type:int(11);not null;default 0;autoUpdateTime" json:"-"`                                          // 更新时间
	DeleteTime        soft_delete.DeletedAt `gorm:"column:delete_time;type:int(11);not null;default 0;" json:"-"`                                                        // 删除时间
}

// TableName UserProfileTags's table name
func (*UserProfileTags) TableName() string {
	return TableNameUserProfileTags
}
