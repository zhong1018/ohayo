package service

import (
	"context"
	"fmt"
	"math/rand"

	cache "ohayo/internal/cache/mapp"
	"ohayo/internal/model"
	"ohayo/pkg/utils"

	"github.com/go-pay/gopay/wechat/v3"
	"github.com/golang-module/carbon/v2"
	"gorm.io/gorm"
)

// PaymentOrderService 订单服务
type PaymentOrderService struct {
	BaseService
}

// NewPaymentOrderService 创建新的订单服务实例
func NewPaymentOrderService(ctx context.Context, db *gorm.DB) *PaymentOrderService {
	return &PaymentOrderService{BaseService: BaseService{db: db, ctx: ctx}}
}

// GetOrderByOriginTransactionId
func (s *PaymentOrderService) GetOrderByOriginTransactionId(transactionId string) (*model.PaymentOrder, error) {
	var order model.PaymentOrder
	if err := s.db.Where("original_transaction_id = ?", transactionId).First(&order).Error; err != nil {
		return &order, err
	}
	return &order, nil
}

// GetOrderById
func (s *PaymentOrderService) GetOrderById(orderId int) (*model.PaymentOrder, error) {
	var order model.PaymentOrder
	if err := s.db.Where("id = ?", orderId).First(&order).Error; err != nil {
		return &order, err
	}
	return &order, nil
}

// TransactionIdIsExistOrder 交易号是否存在订单
func (s *PaymentOrderService) TransactionIdIsExistOrder(transactionId string) (bool, error) {
	var count int64
	if err := s.db.Model(&model.PaymentOrder{}).Where("transaction_id = ?", transactionId).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// PaymentSuccessCreateOrder 支付成功创建订单
func (s *PaymentOrderService) PaymentSuccessCreateOrder(payType int, transactionInfo *wechat.V3DecryptPayResult) (int, error) {
	var userSignUp model.UserSignUp
	if err := s.db.Preload("Activity").Where("order_sn = ?", transactionInfo.OutTradeNo).First(&userSignUp).Error; err != nil {
		return 0, err
	}
	if userSignUp.User.Udid != transactionInfo.Payer.Openid {
		return 0, fmt.Errorf("用户 %s 与订单 %s 不一致", transactionInfo.Payer.Openid, userSignUp.User.Udid)
	}

	// 创建订单
	orderSource := model.OrderSourceWeb
	var price float64
	if userSignUp.User.Gender == model.UserProfileGenderMale {
		price = userSignUp.Activity.ManPrice
	} else {
		price = userSignUp.Activity.WomanPrice
	}
	// 创建订单
	orderInfo, err := s.CreatePayOrder(
		model.OrderTypeActivitySignUp,
		userSignUp.UserID,
		orderSource,
		payType,
		price,
		userSignUp.Activity,
		transactionInfo,
	)
	if err != nil {
		return 0, err
	}

	return orderInfo.ID, nil
}

// 创建订单
func (s *PaymentOrderService) CreatePayOrder(orderType, payUserId, orderSource, payType int, orderPrice float64, activity *model.Activity, transactionInfo *wechat.V3DecryptPayResult) (model.PaymentOrder, error) {

	orderSn := s.createOrderSn(orderType, payType)

	nowTimestamp := int(carbon.Now().Timestamp())
	order := model.PaymentOrder{
		OrderSn:               orderSn,
		OrderSource:           orderSource,
		UserID:                payUserId,
		TransactionID:         transactionInfo.OutTradeNo,
		OriginalTransactionID: transactionInfo.TransactionId,
		ActivityID:            activity.ID,
		OrderStatus:           model.OrderPayStatusSuccess,
		OrderStatusTime:       nowTimestamp,
		OrderCurrency:         transactionInfo.Amount.Currency,
		OrderAmount:           orderPrice,
		PayType:               payType,
		PushTimes:             1,
		PayStatus:             model.OrderPayStatusWait,
		PayStatusTime:         utils.DateTimeToTs(transactionInfo.SuccessTime),
		PayCurrency:           transactionInfo.Amount.PayerCurrency,
		PayAmount:             float64(transactionInfo.Amount.PayerTotal / 100),
		RefundStatus:          model.OrderRefundStatusNotApply,
		RefundStatusTime:      nowTimestamp,
	}
	if err := s.db.Create(&order).Error; err != nil {
		return model.PaymentOrder{}, err
	}

	return order, nil
}

// createOrderSn
// @Description:
// @param userId
// @since 2024-05-10 18:22:43
func (s *PaymentOrderService) createOrderSn(orderType, payType int) (orderSn string) {
	for {
		// 支付渠道+订单类型+秒时间格式+固定位数随机
		randNum := fmt.Sprintf("%04v", rand.New(rand.NewSource(carbon.Now().TimestampNano())).Int63n(1000))
		orderSn = fmt.Sprintf("%d%d%s%s", payType, orderType, carbon.Now(carbon.UTC).Format("ymdHis"), randNum)

		if lockRet := cache.NewUserPaymentCache(s.ctx).SetOrderSnLock(orderSn); lockRet == true {
			break
		}
	}

	return orderSn
}

// UpdateOrderStatusSuccess 处理权益后回调完成
func (s *PaymentOrderService) UpdateOrderStatusSuccess(orderId int) error {
	// 更新订单为处理成功
	err := s.db.Model(&model.PaymentOrder{}).Where("id = ?", orderId).Updates(
		model.PaymentOrder{
			OrderStatus:     model.OrderStatusSuccess,
			OrderStatusTime: int(carbon.Now().Timestamp()),
		},
	).Error
	if err != nil {
		return err
	}

	return err
}
