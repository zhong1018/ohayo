package model

import "gorm.io/plugin/soft_delete"

const TableNameProfileTag = "profile_tag"

const (
	ProfileTagTypeGuestShow       = 1 // 嘉宾展示标签
	ProfileTagTypeExperience      = 2 // 经历标签
	ProfileTagTypeInterest        = 3 // 兴趣标签
	ProfileTagTypeLoveExpectation = 4 // 恋爱期待标签
	ProfileTagTypeLifeStyle       = 5 // 生活方式标签
)

// ProfileTag mapped from table <profile_tag>
type ProfileTag struct {
	ID         int                   `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`                 // 主键ID
	Title      string                `gorm:"column:title;type:varchar(255);not null" json:"title"`                       // 标签标题
	TitleJp    string                `gorm:"column:title_jp;type:varchar(255);not null;default ''" json:"title_jp"`      // 标签标题（日语）
	Type       int                   `gorm:"column:type;type:tinyint;not null;default 1" json:"type"`                    // 标签类型  1.嘉宾展示标签 2.经历标签 3.兴趣标签 4.恋爱期待标签 5.生活方式标签
	CreateTime int                   `gorm:"column:create_time;type:int(11);not null;default 0;autoCreateTime" json:"-"` // 创建时间
	UpdateTime int                   `gorm:"column:update_time;type:int(11);not null;default 0;autoUpdateTime" json:"-"` // 更新时间
	DeleteTime soft_delete.DeletedAt `gorm:"column:delete_time;type:int(11);not null;default 0;" json:"-"`               // 删除时间
}

// TableName ProfileTag's table name
func (*ProfileTag) TableName() string {
	return TableNameProfileTag
}
