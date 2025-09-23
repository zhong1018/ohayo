package model

import "gorm.io/plugin/soft_delete"

const TableNameActivity = "activity"

type Activity struct {
	ID          int                   `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"` // 主键ID
	Title       string                `gorm:"type:varchar(255);not null;comment:活动标题"`
	Desc        string                `gorm:"type:text;not null;comment:活动描述"`
	Location    string                `gorm:"type:varchar(255);not null;comment:活动地点"`
	SignUpLimit int                   `gorm:"column:sign_up_limit;type:int;not null;default:0;comment:报名人数上限"`
	SignUpCount int                   `gorm:"column:sign_up_count;type:int;not null;default:0;comment:已报名人数"`
	BannerImg   string                `gorm:"type:varchar(255);not null;comment:背景图片"`
	Status      int                   `gorm:"column:status;type:tinyint;not null;default 0;comment:活动状态 1.进行中 2.截止报名 3.已结束"`
	StartTime   int64                 `gorm:"type:bigint;not null;comment:活动开始时间"`
	EndTime     int64                 `gorm:"type:bigint;not null;comment:活动结束时间"`
	CreateTime  int                   `gorm:"column:create_time;type:int(11);not null;default 0;autoCreateTime" json:"-"` // 创建时间
	UpdateTime  int                   `gorm:"column:update_time;type:int(11);not null;default 0;autoUpdateTime" json:"-"` // 更新时间
	DeleteTime  soft_delete.DeletedAt `gorm:"column:delete_time;type:int(11);not null;default 0;" json:"-"`               // 删除时间
}

func (a *Activity) TableName() string {
	return TableNameActivity
}
