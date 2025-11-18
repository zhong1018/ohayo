package model

import "gorm.io/plugin/soft_delete"

const TableNameActivity = "activity"

const (
	ActivityStatusOpen  = 1 // 进行中
	ActivityStatusClose = 2 // 截止报名
	ActivityStatusEnd   = 3 // 已结束
)

type Activity struct {
	ID                   int                   `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`                                                          // 主键ID
	Title                string                `gorm:"type:varchar(255);not null;comment:活动标题" json:"title"`                                                                // 活动标题
	Desc                 string                `gorm:"type:text;not null;comment:活动描述" json:"desc"`                                                                         // 活动描述
	Location             string                `gorm:"type:varchar(255);not null;comment:活动地点" json:"location"`                                                             // 活动地点
	ManSignUpLimit       int                   `gorm:"column:man_sign_up_limit;type:smallint;not null;default:0;comment:男生报名人数上限" json:"man_sign_up_limit"`                 // 男生报名人数上限
	WomanSignUpLimit     int                   `gorm:"column:woman_sign_up_limit;type:smallint;not null;default:0;comment:女生报名人数上限" json:"woman_sign_up_limit"`             // 女生报名人数上限
	ManSignUpFakeLimit   int                   `gorm:"column:man_sign_up_fake_limit;type:smallint;not null;default:0;comment:虚拟男生报名人数上限" json:"man_sign_up_fake_limit"`     // 虚拟男生报名人数上限
	WomanSignUpFakeLimit int                   `gorm:"column:woman_sign_up_fake_limit;type:smallint;not null;default:0;comment:虚拟女生报名人数上限" json:"woman_sign_up_fake_limit"` // 虚拟女生报名人数上限
	ManSignUpCount       int                   `gorm:"column:man_sign_up_count;type:smallint;not null;default:0;comment:男生已报名人数"`                                           // 男生已报名人数 这里因为要做轮训做个冗余防止频繁表join
	WomanSignUpCount     int                   `gorm:"column:woman_sign_up_count;type:smallint;not null;default:0;comment:女生已报名人数"`                                         // 女生已报名人数
	ManSignUpFakeCount   int                   `gorm:"column:man_sign_up_fake_count;type:smallint;not null;default:0;comment:男生已报名人数"`                                      // 虚拟男生已报名人数
	WomanSignUpFakeCount int                   `gorm:"column:woman_sign_up_fake_count;type:smallint;not null;default:0;comment:女生已报名人数"`                                    // 虚拟女生已报名人数
	BannerImg            string                `gorm:"type:varchar(255);not null;comment:背景图片" json:"banner_img"`                                                           // 活动背景图片
	IsSignInEnd          int                   `gorm:"column:is_sign_in_end;type:tinyint;not null;default 2;comment:是否签到结束 1.是 2.否" json:"is_sign_in_end"`                  // 是否签到结束 1.是 2.否
	Status               int                   `gorm:"column:status;type:tinyint;not null;default 0;comment:活动状态 1.进行中 2.截止报名 3.已结束" json:"status"`                         // 活动状态 1.进行中 2.截止报名 3.已结束
	ManPrice             float64               `gorm:"column:man_price;type:decimal(10,2);not null;default:0.00;comment:男生报名费用" json:"man_price"`                           // 男生报名费用
	ManPriceJp           float64               `gorm:"column:man_price_jp;type:decimal(10,2);not null;default:0.00;comment:男生报名费用（日元）" json:"man_price_jp"`                 // 男生报名费用（日元）
	WomanPrice           float64               `gorm:"column:woman_price;type:decimal(10,2);not null;default:0.00;comment:女生报名费用" json:"woman_price"`                       // 女生报名费用
	WomanPriceJp         float64               `gorm:"column:woman_price_jp;type:decimal(10,2);not null;default:0.00;comment:女生报名费用（日元）" json:"woman_price_jp"`             // 女生报名费用（日元）
	StartTime            int64                 `gorm:"column:start_time;type:int(11);not null;default 0;comment:活动开始时间" json:"start_time"`                                  // 活动开始时间
	EndTime              int64                 `gorm:"column:end_time;type:int(11);not null;default 0;;comment:活动结束时间" json:"end_time"`                                     // 活动结束时间
	CreateTime           int                   `gorm:"column:create_time;type:int(11);not null;default 0;autoCreateTime" json:"create_time"`                                // 创建时间
	UpdateTime           int                   `gorm:"column:update_time;type:int(11);not null;default 0;autoUpdateTime" json:"update_time"`                                // 更新时间
	DeleteTime           soft_delete.DeletedAt `gorm:"column:delete_time;type:int(11);not null;default 0;" json:"-"`                                                        // 删除时间
}

func (a *Activity) TableName() string {
	return TableNameActivity
}

func (a *Activity) ManSignTotalUpCount() int {
	return a.ManSignUpCount + a.ManSignUpFakeCount
}

func (a *Activity) WomanSignTotalUpCount() int {
	return a.WomanSignUpCount + a.WomanSignUpFakeCount
}
