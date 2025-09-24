package model

import "gorm.io/plugin/soft_delete"

type UserSignUp struct {
	ID            int                   `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`                               // 主键ID
	UserID        int                   `gorm:"column:user_id;type:int;not null;index:idx_user_id,priority:1" json:"user_id"`             // 用户ID
	ActivityID    int                   `gorm:"column:activity_id;type:int;not null;index:idx_activity_id,priority:1" json:"activity_id"` // 活动ID
	LastPaymentId int                   `gorm:"column:last_payment_id;type:int;not null;default 0" json:"last_payment_id"`                // 最后一次支付订单ID
	Status        int                   `gorm:"column:status;type:tinyint;not null;default 0" json:"status"`                              // 报名状态 1.未完成（等待支付完成） 2.已完成
	StatusTime    int                   `gorm:"column:status_time;type:int;not null;default 0" json:"status_time"`                        // 报名状态更新时间
	CreateTime    int                   `gorm:"column:create_time;type:int;not null;default 0;autoCreateTime" json:"-"`                   // 创建时间
	UpdateTime    int                   `gorm:"column:update_time;type:int;not null;default 0;autoUpdateTime" json:"-"`                   // 更新时间
	DeleteTime    soft_delete.DeletedAt `gorm:"column:delete_time;type:int;not null;default 0;" json:"-"`                                 // 删除时间
}
