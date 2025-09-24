package model

import (
	"ohayo/internal/common/consts"

	"gorm.io/plugin/soft_delete"
)

const (
	// 订单来源
	OrderSourceIOS     = consts.PlatformIOS     // iOS端
	OrderSourceAndroid = consts.PlatformAndroid // Android端
	OrderSourceWeb     = consts.PlatformWeb     // Web端
	OrderSourceThird   = 4                      // 第三方平台

	// 订单状态:1待处理,2处理回调中,3处理成功,4处理失败,5取消订单(未支付等)
	OrderStatusWait       = 1
	OrderStatusInCallback = 2
	OrderStatusSuccess    = 3
	OrderStatusFail       = 4
	OrderStatusCancel     = 5

	// 订单类型
	OrderTypeCoin = consts.EquityTypeCoin // 购买代币

	// 订单支付状态
	OrderPayStatusWait    = 1 // 待支付
	OrderPayStatusHandle  = 2 // 支付处理中
	OrderPayStatusSuccess = 3 // 支付成功
	OrderPayStatusFail    = 4 // 支付失败
	OrderPayStatusTimeOut = 5 // 支付超时
	OrderPayStatusCancel  = 6 // 取消支付

	// 退款状态
	OrderRefundStatusNotApply = 1 // 未申请退款
	OrderRefundStatusApply    = 2 // 申请退款
	OrderRefundStatusSuccess  = 3 // 退款成功
	OrderRefundStatusFail     = 4 // 退款失败
	OrderRefundStatusClosed   = 5 // 撤销退款

	// 补单方式
	OrderFixTypeApp    = 1
	OrderFixTypeManage = 2

	// 支付方式
	OrderPayTypeWxMappPay = consts.PayTypeWxMappPay // 微信小程序支付
	OrderPayTypeWxWebPay  = consts.PayTypeWxWebPay  // 微信服务号支付
	OrderPayTypeApple     = consts.PayTypeApple     // Apple Pay
	OrderPayTypeGoogle    = consts.PayTypeGoogle    // Google Pay
)

const TableNamePaymentOrder = "payment_order"

// PaymentOrder 支付订单表
// @table payment_order
type PaymentOrder struct {
	ID                    int                   `gorm:"column:id;type:int;primaryKey;autoIncrement:true;comment:主键ID" json:"id"`
	OrderSn               string                `gorm:"column:order_sn;type:varchar(255);not null;index:idx_order_sn,priority:1;comment:订单编号" json:"order_sn"`
	OrderSource           int                   `gorm:"column:order_source;type:tinyint(11);not null;comment:订单来源 1 iOS端 2 Android端 3 Web端 4 第三方平台" json:"order_source"`
	UserID                int                   `gorm:"column:user_id;type:int;not null;index:idx_user_id,priority:1;comment:支付用户ID" json:"user_id"`
	ActivityID            int                   `gorm:"column:activity_id;type:int;not null;index:idx_activity_id,priority:1;comment:活动ID" json:"activity_id"`
	ProductID             int                   `gorm:"column:product_id;type:int;not null;index:idx_product_id,priority:1;comment:产品ID" json:"product_id"`
	ThirdProductID        string                `gorm:"column:third_product_id;type:varchar(100);not null;comment:第三方产品ID" json:"third_product_id"`
	TransactionID         string                `gorm:"column:transaction_id;type:varchar(100);not null;index:idx_app_transaction_id,priority:2;comment:支付平台交易ID" json:"transaction_id"`
	OriginalTransactionID string                `gorm:"column:original_transaction_id;type:varchar(100);not null;index:idx_app_original_transaction_id,priority:2;comment:原始交易ID" json:"original_transaction_id"`
	ThirdToken            string                `gorm:"column:third_token;type:varchar(300);not null;comment:第三方purchase token" json:"third_token"`
	OrderType             int                   `gorm:"column:order_type;type:tinyint;not null;comment:订单类型 1代币" json:"order_type"`
	OrderStatus           int                   `gorm:"column:order_status;type:tinyint;not null;comment:订单状态 1待处理 2处理回调中 3处理成功 4处理失败 5取消订单" json:"order_status"`
	OrderStatusTime       int                   `gorm:"column:order_status_time;type:int;not null;comment:状态更新时间" json:"order_status_time"`
	OrderCurrency         string                `gorm:"column:order_currency;type:varchar(10);not null;comment:订单币种" json:"order_currency"`
	OrderAmount           float64               `gorm:"column:order_amount;type:decimal(10,2);not null;default:0.00;comment:订单金额" json:"order_amount"`
	PayType               int                   `gorm:"column:pay_type;type:tinyint;not null;comment:支付方式 1微信小程序支付 2微信服务号支付 3Apple Pay 4Google Pay" json:"pay_type"`
	PayCurrency           string                `gorm:"column:pay_currency;type:varchar(10);not null;comment:支付币种" json:"pay_currency"`
	PayAmount             float64               `gorm:"column:pay_amount;type:decimal(10,2);not null;default:0.00;comment:支付金额" json:"pay_amount"`
	PayStatus             int                   `gorm:"column:pay_status;type:tinyint;not null;comment:支付状态 1待支付 2支付处理中 3支付成功 4支付失败 5支付超时 6取消支付" json:"pay_status"`
	PayStatusTime         int                   `gorm:"column:pay_status_time;type:int;not null;comment:支付状态变更时间" json:"pay_status_time"`
	RefundCurrency        string                `gorm:"column:refund_currency;type:varchar(10);not null;comment:退款币种" json:"refund_currency"`
	RefundAmount          float64               `gorm:"column:refund_amount;type:decimal(10,2);not null;default:0.00;comment:退款金额" json:"refund_amount"`
	RefundStatus          int                   `gorm:"column:refund_status;type:tinyint;not null;comment:退款状态 1未申请退款 2申请退款 3退款成功 4退款失败 5撤销退款" json:"refund_status"`
	RefundStatusTime      int                   `gorm:"column:refund_status_time;type:int;not null;comment:退款状态更新时间" json:"refund_status_time"`
	FixOrderType          int                   `gorm:"column:fix_order_type;type:tinyint;not null;comment:补单方式 0非补单 1客户端 2后台" json:"fix_order_type"`
	FixOrderID            string                `gorm:"column:fix_order_id;type:varchar(255);not null;comment:补单平台订单号" json:"fix_order_id"`
	Remark                string                `gorm:"column:remark;type:varchar(500);not null;comment:订单备注" json:"remark"`
	PushTimes             int                   `gorm:"column:push_times;type:smallint;not null;comment:回调推送次数" json:"push_times"`
	CreateTime            int                   `gorm:"column:create_time;type:int(11);not null;default 0;autoCreateTime;comment:创建时间" json:"-"`
	UpdateTime            int                   `gorm:"column:update_time;type:int(11);not null;default 0;autoUpdateTime;comment:更新时间" json:"-"`
	DeleteTime            soft_delete.DeletedAt `gorm:"column:delete_time;type:int(11);not null;default 0;comment:删除时间" json:"-"`
}

// TableName PaymentOrder's table name
func (*PaymentOrder) TableName() string {
	return TableNamePaymentOrder
}
