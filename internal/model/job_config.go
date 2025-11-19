package model

import "gorm.io/plugin/soft_delete"

const TableNameJobConfig = "job_config"

const (
	JobConfigOtherJobId = 1 // 其他职业的id
)

// JobConfig mapped from table <job_config>
type JobConfig struct {
	ID         int                   `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`             // 主键ID
	Name       string                `gorm:"column:name;type:varchar(100);not null;default ''" json:"name"`          // 职业名称
	NameJp     string                `gorm:"column:name_jp;type:varchar(100);not null;default ''" json:"name_jp"`    // 职业名称（日语）
	Icon       string                `gorm:"column:icon;type:varchar(255);not null;default ''" json:"icon"`          // 图标
	Sort       int                   `gorm:"column:sort;type:tinyint;not null;default 0" json:"sort"`                // 排序
	CreateTime int                   `gorm:"column:create_time;type:int;not null;default 0;autoCreateTime" json:"-"` // 创建时间
	UpdateTime int                   `gorm:"column:update_time;type:int;not null;default 0;autoUpdateTime" json:"-"` // 更新时间
	DeleteTime soft_delete.DeletedAt `gorm:"column:delete_time;type:int;not null;default 0;" json:"-"`               // 删除时间
}

// TableName JobConfig's table name
func (*JobConfig) TableName() string {
	return TableNameJobConfig
}
