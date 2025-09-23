package entity

import (
	"context"
	"fmt"

	"ohayo/internal/common/consts"
	"ohayo/internal/factory/handle_equity"
	"ohayo/internal/factory/payment"
	"ohayo/internal/model"
	"ohayo/internal/request/common"
	"ohayo/internal/service"
	"ohayo/pkg/feishu_msg"
	"ohayo/pkg/utils"

	"gorm.io/gorm"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2024/5/6 17:07

type PaymentEntity struct {
	BaseEntity
}

func NewPaymentEntity(ctx context.Context, db *gorm.DB) *PaymentEntity {
	return &PaymentEntity{BaseEntity{ctx: ctx, db: db}}
}

// 支付成功发放权益
func (e *PaymentEntity) PaymentSuccessAddEquity(orderId int, paymentInfo payment.PaymentInfo) error {
	orderInfo, err := service.NewOrderService(e.ctx, e.db).GetOrderById(orderId)
	if err != nil {
		return err
	}

	// 发放对应权益
	equityFactory, err := handle_equity.NewEquityFactory(e.ctx, e.db, orderInfo.OrderType)
	if err != nil {
		return err
	}

	handleRet, err := equityFactory.OrderSuccess(orderInfo, paymentInfo)
	if err != nil {
		return err
	}

	// 更新订单处理状态
	if handleRet == true {
		if err := service.NewUserPaymentService(e.ctx, e.db).UpdateOrderStatusSuccess(orderId); err != nil {
			return err
		}
	}

	// 非迁移订单需要主动消费商品 Google 订单消耗商品后，需要通知 google pay
	if orderInfo.PayType == model.OrderPayTypeGoogle {
		paymentFactory, err := payment.NewPayFactory(orderInfo.PayType, paymentInfo.PackageName)
		if err != nil {
			return err
		}
		if orderInfo.OrderType == model.OrderTypeCoin {
			// 消费商品 Google 订单消耗商品后，需要通知 google pay
			err = paymentFactory.EnsureConsumeProduct(payment.ThirdOrderInfo{
				PackageName: paymentInfo.PackageName,
				Token:       paymentInfo.Token,
				ProductId:   paymentInfo.ProductId,
			})
			if err != nil {
				return err
			}
		} else {
			// 订阅订单 要去 Ack
			err = paymentFactory.AckSubscribeProduct(payment.ThirdOrderInfo{
				PackageName:      paymentInfo.PackageName,
				Token:            paymentInfo.Token,
				ProductId:        paymentInfo.ProductId,
				DeveloperPayload: paymentInfo.DeveloperPayload,
			})
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// HandleOrderPayment
// @Description: 处理交易支付
// @receiver e
// @param params
// @return error
// @since 2025-02-11 15:07:27
func (e *PaymentEntity) HandleOrderPayment(params common.CheckOrderStatusReq) error {

	payType := params.PayType
	transactionId := params.TransactionId

	// transactionId如果已经存在订单表中直接跳过
	existRet, err := service.NewOrderService(e.ctx, e.db).TransactionIdIsExistOrder(transactionId)
	if err != nil {
		return err
	}
	if existRet == true {
		return nil
	}

	// 验证支付结果
	userPaymentService := service.NewUserPaymentService(e.ctx, e.db)

	checkOrderPaymentReq := common.CheckOrderPaymentReq{
		TransactionId:  params.TransactionId,
		ThirdToken:     params.ThirdToken,
		ThirdProductId: params.ThirdProductId,
		PayType:        params.PayType,
		UserId:         params.UserId,
		PackageName:    params.PackageName,
		AppID:          params.AppID,
	}
	paymentInfo, err := userPaymentService.CheckOrderPayment(checkOrderPaymentReq)
	if err != nil {
		return err
	}

	// 如果获取到的用户ID为空 用本次请求的用户ID
	if paymentInfo.UserId == "" {
		paymentInfo.UserId = utils.UserID2UUID(params.UserId)
	}

	// 如果支付类型是APPLE 检查原始交易号和支付时间是否存在, 避免出现同一笔交易不同交易号的问题
	if params.PayType == consts.PayTypeApple {
		orderService := service.NewOrderService(e.ctx, e.db)
		orderInfo, err := orderService.GetOrderByOTidPurchaseTime(utils.UserUUID2ID(paymentInfo.UserId), paymentInfo.OriginalTransactionId, paymentInfo.PurchaseDate)
		if err != nil {
			return err
		}

		// 如果有相同原始交易号和支付时间的. 代表已经被APPLE回调处理过了. 本次通过API接口请求进来不再处理
		if orderInfo.ID != 0 {
			return nil
		}
	}

	// 创建订单
	orderId, err := userPaymentService.PaymentSuccessCreateOrder(payType, params.AppID, paymentInfo.UserId, paymentInfo.ProductId)
	if err != nil {
		return err
	}

	// 更新订单状态
	if err := userPaymentService.UpdateOrderPaymentSuccess(orderId, paymentInfo); err != nil {
		return err
	}

	// 发放权益
	if err := e.PaymentSuccessAddEquity(orderId, paymentInfo); err != nil {
		return err
	}

	// 如果是补单来源 更新为补单类型
	if params.FixOrderType != 0 && params.FixOrderId != "" {
		err = userPaymentService.UpdateOrderFixType(orderId, params.FixOrderType, params.FixOrderId)
		if err != nil {
			return err
		}
	}

	// 上报adjust
	err = userPaymentService.ReportAdjustRevenue(utils.UserUUID2ID(paymentInfo.UserId), orderId, paymentInfo.PackageName)
	if err != nil {
		// 错误不需要返回往上报 飞书通知一下
		feishu_msg.SendMsg(fmt.Sprintf("ReportAdjustRevenue上报异常, %s", err.Error()))
	}

	return nil
}
