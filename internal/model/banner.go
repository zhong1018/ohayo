package model

import "gorm.io/plugin/soft_delete"

const TableNameBanner = "banner"

const (
	BannerStatusEnable  = 1
	BannerStatusDisable = 2
)

type Banner struct {
	ID         int                   `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`                        // 主键ID
	Title      string                `gorm:"type:varchar(255);not null;comment:横幅标题" json:"title"`                            // 横幅标题
	Desc       string                `gorm:"type:text;not null;comment:横幅描述" json:"desc"`                                     // 横幅描述
	BannerImg  string                `gorm:"type:varchar(255);not null;comment:背景图片" json:"banner_img"`                      // 背景图片
	Status     int                   `gorm:"column:status;type:tinyint;not null;default 1;comment:活动状态 1.启用 2.禁用" json:"status"` // 活动状态 1.启用 2.禁用
	JumpUri    string                `gorm:"type:varchar(255);not null;comment:跳转路径" json:"jump_uri"`                        // 跳转路径
	CreateTime int                   `gorm:"column:create_time;type:int(11);not null;default 0;autoCreateTime" json:"create_time"` // 创建时间
	UpdateTime int                   `gorm:"column:update_time;type:int(11);not null;default 0;autoUpdateTime" json:"update_time"` // 更新时间
	DeleteTime soft_delete.DeletedAt `gorm:"column:delete_time;type:int(11);not null;default 0;" json:"-"`                    // 删除时间
}

func (b *Banner) TableName() string {
	return TableNameBanner
}
