package entity

import (
	"context"

	"ohayo/internal/factory/handle_equity"
	"ohayo/internal/service"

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
func (e *PaymentEntity) PaymentSuccessAddEquity(orderId int) error {
	orderInfo, err := service.NewPaymentOrderService(e.ctx, e.db).GetOrderById(orderId)
	if err != nil {
		return err
	}

	// 发放对应权益
	equityFactory, err := handle_equity.NewEquityFactory(e.ctx, e.db, orderInfo.OrderType)
	if err != nil {
		return err
	}

	handleRet, err := equityFactory.OrderSuccess(orderInfo)
	if err != nil {
		return err
	}

	// 更新订单处理状态
	if handleRet == true {
		if err := service.NewPaymentOrderService(e.ctx, e.db).UpdateOrderStatusSuccess(orderId); err != nil {
			return err
		}
	}

	return nil
}
