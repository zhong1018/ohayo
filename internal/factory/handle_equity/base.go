package handle_equity

import (
	"context"
	"errors"

	"gorm.io/gorm"

	_const "ohayo/internal/common/consts"
	"ohayo/internal/factory/payment"
	"ohayo/internal/model"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2023/1/31 17:54
type BaseInterface interface {
	// 订单购买成功
	OrderSuccess(orderInfo *model.PaymentOrder, paymentInfo payment.PaymentInfo) (bool, error)
	// 订单退款成功
	OrderRefund(orderInfo *model.PaymentOrder) error
	// 系统赠送
	SystemGift(giftRecord *model.SystemGiftRecord, userInfo model.User) error
}

type BaseStruct struct {
	db  *gorm.DB
	ctx context.Context
}

func NewEquityFactory(ctx context.Context, db *gorm.DB, equityType int) (factory BaseInterface, err error) {
	switch equityType {
	case _const.EquityTypeCoin:
		factory = &Coin{BaseStruct{ctx: ctx, db: db}}
	default:
		return factory, errors.New("初始化订单权益类型异常")
	}

	return factory, nil
}
