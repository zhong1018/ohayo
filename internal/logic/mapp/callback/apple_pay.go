package callback

import (
	"context"
	"errors"
	"fmt"

	"ohayo/pkg/feishu_msg"

	"gorm.io/gorm"

	"ohayo/internal/entity"
	"ohayo/internal/factory/handle_equity"
	"ohayo/internal/factory/payment"
	"ohayo/internal/model"
	"ohayo/internal/service"
	"ohayo/pkg/utils"

	"github.com/go-pay/gopay/apple"
	"github.com/golang-module/carbon/v2"
	"github.com/shopspring/decimal"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2024/5/7 16:19

type ApplePayLogic struct {
	BaseLogic
	subType string
	appId   int
}

// NewApplePayLogic
// @Description:
// @return *ApplePayLogic
// @since 2024-05-18 14:15:06
func NewApplePayLogic(ctx context.Context, db *gorm.DB, subType string, appId int) *ApplePayLogic {
	return &ApplePayLogic{BaseLogic: BaseLogic{ctx: ctx, db: db}, subType: subType, appId: appId}
}

// 退款
func (l *ApplePayLogic) Refund(transactionInfo *apple.TransactionInfo) error {

	// 查询订单
	orderService := service.NewOrderService(l.ctx, l.db)
	orderInfo, err := orderService.GetOrderByTransactionId(transactionInfo.TransactionId)
	if err != nil {
		return err
	}

	if orderInfo.RefundStatus == model.OrderRefundStatusSuccess {
		return nil
	}

	refundAmount := decimal.NewFromInt(transactionInfo.Price).Div(decimal.NewFromInt(1000)).Round(2).InexactFloat64()
	refundTime := int(carbon.CreateFromTimestampMilli(transactionInfo.RevocationDate).Timestamp())

	// 更新订单
	err = service.NewUserPaymentService(l.ctx, l.db).UpdateOrderRefundSuccess(orderInfo.ID, refundAmount, refundTime, transactionInfo.Currency)
	if err != nil {
		return err
	}

	// 处理权益
	equityFactory, err := handle_equity.NewEquityFactory(l.ctx, l.db, orderInfo.OrderType)
	if err != nil {
		return err
	}
	err = equityFactory.OrderRefund(orderInfo)
	if err != nil {
		return err
	}

	return nil
}

// 一次性购买(消耗性、非消耗性或非续订订阅)
func (l *ApplePayLogic) OneTimeCharge(transactionInfo *apple.TransactionInfo) error {

	// 创建订单
	orderId, isExist, paymentInfo, err := l.createOrder(transactionInfo)
	if err != nil {
		return err
	}
	if isExist == true {
		return nil
	}

	// 发放权益
	if err := entity.NewPaymentEntity(l.ctx, l.db).PaymentSuccessAddEquity(orderId, *paymentInfo); err != nil {
		return err
	}

	return nil
}

// 创建订单
func (l *ApplePayLogic) createOrder(transactionInfo *apple.TransactionInfo) (orderId int, isExist bool, paymentInfo *payment.PaymentInfo, err error) {

	orderService := service.NewOrderService(l.ctx, l.db)
	existRet, err := orderService.TransactionIdIsExistOrder(transactionInfo.TransactionId)
	if err != nil {
		return orderId, false, nil, err
	}
	// 交易号处理过
	if existRet == true {
		return orderId, true, nil, nil
	}

	paymentInfo = &payment.PaymentInfo{
		UserId:                transactionInfo.AppAccountToken,
		ProductId:             transactionInfo.ProductId,
		Currency:              transactionInfo.Currency,
		Price:                 decimal.NewFromInt(transactionInfo.Price).Div(decimal.NewFromInt(1000)).Round(2).InexactFloat64(),
		PurchaseDate:          int(carbon.CreateFromTimestampMilli(transactionInfo.PurchaseDate).Timestamp()),
		TransactionId:         transactionInfo.TransactionId,
		OriginalTransactionId: transactionInfo.OriginalTransactionId,
		PaymentSource:         model.OrderPayTypeApple,
		PackageName:           transactionInfo.BundleId,
		Token:                 transactionInfo.TransactionId,
	}

	// 如果获取到的用户ID为空 用原始交易ID查询一下是否有记录
	if paymentInfo.UserId == "" {
		originOrderInfo, err := orderService.GetOrderByTransactionId(transactionInfo.OriginalTransactionId)
		if err != nil {
			return orderId, false, nil, errors.New("用户ID为空并未查询到原始交易订单")
		}

		paymentInfo.UserId = utils.UserID2UUID(originOrderInfo.UserID)
	}

	userPaymentService := service.NewUserPaymentService(l.ctx, l.db)

	// 如果是苹果支付类型 检查原始交易号和支付时间是否存在, 避免出现同一笔交易不同交易号的问题
	orderInfo, err := orderService.GetOrderByOTidPurchaseTime(utils.UserUUID2ID(paymentInfo.UserId), paymentInfo.OriginalTransactionId, paymentInfo.PurchaseDate)
	if err != nil {
		return orderId, false, nil, err
	}

	// 如果有相同原始交易号和支付时间的. 代表已经被API回调处理过了. 本次通过APPLE回调请求进来则修改交易号
	if orderInfo.ID != 0 {
		err = l.db.Model(&model.PaymentOrder{}).Where("id = ?", orderInfo.ID).Update("transaction_id", paymentInfo.TransactionId).Error
		if err != nil {
			return orderInfo.ID, false, nil, err
		}

		return orderInfo.ID, true, nil, nil
	}

	// 创建订单
	orderId, err = userPaymentService.PaymentSuccessCreateOrder(model.OrderPayTypeApple, l.appId, paymentInfo.UserId, paymentInfo.ProductId)
	if err != nil {
		return orderId, false, nil, err
	}

	// 更新订单为支付成功
	if err = userPaymentService.UpdateOrderPaymentSuccess(orderId, *paymentInfo); err != nil {
		return orderId, false, nil, err
	}

	// 上报adjust
	err = userPaymentService.ReportAdjustRevenue(utils.UserUUID2ID(paymentInfo.UserId), orderId, paymentInfo.PackageName)
	if err != nil {
		// 错误不需要返回往上报 飞书通知一下
		feishu_msg.SendPayMsg(fmt.Sprintf("ReportAdjustRevenue上报异常, %s", err.Error()))
	}

	return orderId, false, paymentInfo, nil
}
