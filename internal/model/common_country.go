package model

import "gorm.io/plugin/soft_delete"

const (
	// DefaultCountryID 默认国家ID
	DefaultCountryID = 246

	// DefaultCountryCode 默认国家代码
	DefaultCountryCode = "OT"
)

const TableNameCommonCountry = "common_country"

// CommonCountry mapped from table <common_country>
type CommonCountry struct {
	ID         int                   `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`                 // 主键ID
	Name       string                `gorm:"column:name;type:varchar(255);not null" json:"name"`                         // 国家名称
	Ename      string                `gorm:"column:ename;type:varchar(255);not null" json:"ename"`                       // 英文名称
	Code       string                `gorm:"column:code;type:varchar(10);not null" json:"code"`                          // 国家代码
	Sort       int                   `gorm:"column:sort;type:smallint;not null" json:"sort"`                             // 排序
	Status     int                   `gorm:"column:status;type:tinyint;not null" json:"status"`                          // 状态 1启用 2禁用
	CreateTime int                   `gorm:"column:create_time;type:int(11);not null;default 0;autoCreateTime" json:"-"` // 创建时间
	UpdateTime int                   `gorm:"column:update_time;type:int(11);not null;default 0;autoUpdateTime" json:"-"` // 更新时间
	DeleteTime soft_delete.DeletedAt `gorm:"column:delete_time;type:int(11);not null;default 0;" json:"-"`               // 删除时间
}

// TableName CommonCountry's table name
func (*CommonCountry) TableName() string {
	return TableNameCommonCountry
}
