package model

import (
	_const "ohayo/internal/common/consts"

	"gorm.io/plugin/soft_delete"
)

const (
	// 回调来源
	WebHookCallbackSourceWeChat = _const.OrderPayTypeWechat // WeChat
	WebHookCallbackSourceApple  = _const.PayTypeApple  // Apple
	WebHookCallbackSourceGoogle = _const.PayTypeGoogle // Google
)

const TableNamePaymentWebhookLog = "payment_webhook_log"

// PaymentWebhookLog mapped from table <payment_webhook_log>
type PaymentWebhookLog struct {
	ID               int                   `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`                                                 // 主键ID
	NotificationUUID string                `gorm:"column:notification_uuid;type:varchar(40);not null" json:"notification_uuid"`                                // 通知UUID
	TransactionID    string                `gorm:"column:transaction_id;type:varchar(100);not null;index:idx_transaction_id,priority:1" json:"transaction_id"` // 第三方交易号
	CallbackParams   string                `gorm:"column:callback_params;type:text;not null" json:"callback_params"`                                           // 回调参数
	Result           string                `gorm:"column:result;type:text;not null" json:"result"`                                                             // 处理结果
	CallbackSource   int                   `gorm:"column:callback_source;type:tinyint;not null" json:"callback_source"`                                        // 回调来源 1apple 2google
	CreateTime       int                   `gorm:"column:create_time;type:int(11);not null;default 0;autoCreateTime" json:"-"`                                 // 创建时间
	UpdateTime       int                   `gorm:"column:update_time;type:int(11);not null;default 0;autoUpdateTime" json:"-"`                                 // 更新时间
	DeleteTime       soft_delete.DeletedAt `gorm:"column:delete_time;type:int(11);not null;default 0;" json:"-"`                                               // 删除时间
}

// TableName PaymentWebhookLog's table name
func (*PaymentWebhookLog) TableName() string {
	return TableNamePaymentWebhookLog
}
