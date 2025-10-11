package model

import "gorm.io/plugin/soft_delete"

const TableNameProfileTag = "profile_tag"

// ProfileTag mapped from table <profile_tag>
type ProfileTag struct {
	ID         int                   `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`                 // 主键ID
	Title      string                `gorm:"column:title;type:varchar(255);not null" json:"title"`                       // 标签标题
	CreateTime int                   `gorm:"column:create_time;type:int(11);not null;default 0;autoCreateTime" json:"-"` // 创建时间
	UpdateTime int                   `gorm:"column:update_time;type:int(11);not null;default 0;autoUpdateTime" json:"-"` // 更新时间
	DeleteTime soft_delete.DeletedAt `gorm:"column:delete_time;type:int(11);not null;default 0;" json:"-"`               // 删除时间
}

// TableName ProfileTag's table name
func (*ProfileTag) TableName() string {
	return TableNameProfileTag
}
