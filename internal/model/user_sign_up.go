package model

import "gorm.io/plugin/soft_delete"

const (
	UserNoSignUped              = 0 // 未报名
	UserSignUpStatusUncompleted = 1 // 已报名（待付款）
	UserSignUpStatusCompleted   = 2 // 已报名（已付款/待参加）
	UserSignUpStatusCheckedIn   = 3 // 已签到
	UserSignUpStatusAttended    = 4 // 已参加
	UserSignUpCanceled          = 5 // 已取消
	UserSignUpStatusExpired     = 6 // 已过期
)

const TableNameUserSignUp = "user_sign_up"

type UserSignUp struct {
	ID               int                   `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`                                     // 主键ID
	UserID           int                   `gorm:"column:user_id;type:int;not null;index:idx_user_id,priority:1" json:"user_id"`                   // 用户ID
	ActivityID       int                   `gorm:"column:activity_id;type:int;not null;index:idx_activity_id,priority:1" json:"activity_id"`       // 活动ID
	PrepayID         string                `gorm:"column:prepay_id;type:varchar(255);not null" json:"prepay_id"`                                   // 预订单ID
	PrepayPrice      float64               `gorm:"column:prepay_price;type:decimal(10,2);not null;default:0.00;comment:预订单金额" json:"prepay_price"` // 预订单金额
	PrepayCreateTime int                   `gorm:"column:prepay_create_time;type:int;not null;default 0" json:"prepay_create_time"`                // 预订单创建时间
	OrderSn          string                `gorm:"column:order_sn;type:varchar(255);not null;default ''" json:"order_sn"`                          // 订单号 每次预订单生成的时候重新生成
	Status           int                   `gorm:"column:status;type:tinyint;not null;default 0" json:"status"`                                    // 报名状态: 0=未报名, 1=待付款, 2=已报名(已付款), 3=已签到, 4=已参加, 5=已取消, 6=已过期
	CompletedTime    int                   `gorm:"column:completed_time;type:int;not null;default 0" json:"completed_time"`                        // 报名完成时间
	StatusTime       int                   `gorm:"column:status_time;type:int;not null;default 0" json:"status_time"`                              // 最后一次取消报名的时间
	CreateTime       int                   `gorm:"column:create_time;type:int;not null;default 0;autoCreateTime" json:"-"`                         // 创建时间
	UpdateTime       int                   `gorm:"column:update_time;type:int;not null;default 0;autoUpdateTime" json:"-"`                         // 更新时间
	DeleteTime       soft_delete.DeletedAt `gorm:"column:delete_time;type:int;not null;default 0;" json:"-"`                                       // 删除时间
	Activity         *Activity             `gorm:"foreignKey:ActivityID;references:ID" json:"-"`                                                   // 活动
	User             *User                 `gorm:"foreignKey:UserID;references:ID" json:"-"`                                                       // 用户
	UserProfile      *UserProfile          `gorm:"foreignKey:UserID;references:UserID" json:"user_profile"`                                        // 用户信息表
}

func (u *UserSignUp) TableName() string {
	return TableNameUserSignUp
}
