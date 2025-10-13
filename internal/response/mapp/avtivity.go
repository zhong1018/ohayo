package mapp

import (
	"ohayo/internal/request"
)

type ListActivityResp struct {
	List []*ActivityItem `json:"list"`
	request.PageReq
}

type DetailActivityResp struct {
	Item *ActivityItem `json:"item"`
}

type SignUpActivityResp struct {
	PrepayID string `json:"prepay_id"` // 预订单id
}

type ActivityItem struct {
	ID               int                `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`                                              // 主键ID
	Title            string             `gorm:"type:varchar(255);not null;comment:活动标题" json:"title"`                                                    // 活动标题
	Desc             string             `gorm:"type:text;not null;comment:活动描述" json:"desc"`                                                             // 活动描述
	Location         string             `gorm:"type:varchar(255);not null;comment:活动地点" json:"location"`                                                 // 活动地点
	ManSignUpLimit   int                `gorm:"column:man_sign_up_limit;type:smallint;not null;default:0;comment:男生报名人数上限" json:"man_sign_up_limit"`     // 男生报名人数上限
	WomanSignUpLimit int                `gorm:"column:woman_sign_up_limit;type:smallint;not null;default:0;comment:女生报名人数上限" json:"woman_sign_up_limit"` // 女生报名人数上限
	ManSignUpCount   int                `gorm:"column:man_sign_up_count;type:smallint;not null;default:0;comment:已报名男生人数" json:"man_sign_up_count"`      // 已报名男生人数
	WomanSignUpCount int                `gorm:"column:woman_sign_up_count;type:smallint;not null;default:0;comment:已报名女生人数" json:"woman_sign_up_count"`  // 已报名女生人数
	BannerImg        string             `gorm:"type:varchar(255);not null;comment:背景图片" json:"banner_img"`                                               // 活动背景图片
	Status           int                `gorm:"column:status;type:tinyint;not null;default 0;comment:活动状态 1.进行中 2.截止报名 3.已结束" json:"status"`             // 活动状态 1.进行中 2.截止报名 3.已结束
	SignUpStatus     int                `gorm:"column:sign_up_status;type:tinyint;not null;default 0;comment:报名状态 1.已报名 2.未报名" json:"sign_up_status"`    // 用户报名状态 0.未报名 1.已报名（未付款） 2.已报名（已付款）
	ManPrice         float64            `gorm:"column:man_price;type:decimal(10,2);not null;default:0.00;comment:男生报名费用" json:"man_price"`               // 男生报名费用
	ManPriceJp       float64            `gorm:"column:man_price_jp;type:decimal(10,2);not null;default:0.00;comment:男生报名费用（日元）" json:"man_price_jp"`     // 男生报名费用（日元）
	WomanPrice       float64            `gorm:"column:woman_price;type:decimal(10,2);not null;default:0.00;comment:女生报名费用" json:"woman_price"`           // 女生报名费用
	WomanPriceJp     float64            `gorm:"column:woman_price_jp;type:decimal(10,2);not null;default:0.00;comment:女生报名费用（日元）" json:"woman_price_jp"` // 女生报名费用（日元）
	Profiles         []*UserProfileItem `gorm:"-" json:"profiles"`                                                                                       // 报名的用户列表
	StartTime        int64              `gorm:"column:start_time;type:int(11);not null;default 0;comment:活动开始时间" json:"start_time"`                      // 活动开始时间
	EndTime          int64              `gorm:"column:end_time;type:int(11);not null;default 0;;comment:活动结束时间" json:"end_time"`                         // 活动结束时间
}

type UserProfileItem struct {
	ID       int      `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`                       // 主键ID
	UserID   int      `gorm:"column:user_id;type:int;not null;comment:用户ID" json:"user_id"`                     // 用户ID
	Nickname string   `gorm:"type:varchar(255);not null;comment:用户昵称" json:"nickname"`                          // 用户昵称
	Avatar   string   `gorm:"type:varchar(255);not null;comment:用户头像" json:"avatar"`                            // 用户头像
	Gender   int      `gorm:"column:gender;type:tinyint;not null;default 0;comment:用户性别 1.男 2.女" json:"gender"` // 用户性别 1.男 2.女
	Tags     []string `gorm:"-" json:"tags"`                                                                    // 用户标签
}

type AvtivitySignUpInfoResp struct {
	Gender int                       `json:"gender"` // 用户性别 1.男 2.女
	List   []*AvtivitySignUpInfoItem `json:"list"`
}

type AvtivitySignUpInfoItem struct {
	ID               int `json:"id"`                  // 活动id
	ManSignUpLimit   int `json:"man_sign_up_limit"`   // 已报名男生上限
	ManSignUpCount   int `json:"man_sign_up_count"`   // 已报名男生人数
	WomanSignUpLimit int `json:"woman_sign_up_limit"` // 已报名女生上限
	WomanSignUpCount int `json:"woman_sign_up_count"` // 已报名女生人数
}
