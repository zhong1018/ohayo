package callback

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/go-pay/gopay/wechat/v3"
	"gorm.io/gorm"

	"ohayo/internal/entity"
	"ohayo/internal/model"
	"ohayo/internal/service"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2024/5/7 16:19

type WeChatPayLogic struct {
	BaseLogic
	subType string
}

// NewWeChatPayLogic
// @Description:
// @return *WeChatPayLogic
// @since 2024-05-18 14:15:06
func NewWeChatPayLogic(ctx context.Context, db *gorm.DB, subType string) *WeChatPayLogic {
	return &WeChatPayLogic{BaseLogic: BaseLogic{ctx: ctx, db: db}, subType: subType}
}

// 一次性购买(消耗性、非消耗性或非续订订阅)
func (l *WeChatPayLogic) OneTimeCharge(transactionInfo *wechat.V3DecryptPayResult) error {

	// 创建订单
	orderId, isExist, err := l.createOrder(transactionInfo)
	if err != nil {
		return err
	}
	if isExist == true {
		return nil
	}

	// 发放权益
	if err := entity.NewPaymentEntity(l.ctx, l.db).PaymentSuccessAddEquity(orderId); err != nil {
		return err
	}

	return nil
}

// 创建订单
func (l *WeChatPayLogic) createOrder(transactionInfo *wechat.V3DecryptPayResult) (orderId int, isExist bool, err error) {
	orderService := service.NewPaymentOrderService(l.ctx, l.db)
	existRet, err := orderService.TransactionIdIsExistOrder(transactionInfo.TransactionId)
	if err != nil {
		return orderId, false, err
	}
	// 交易号处理过
	if existRet == true {
		return orderId, true, nil
	}

	// 如果获取到的用户ID为空 用原始交易ID查询一下是否有记录
	if transactionInfo.Payer == nil || transactionInfo.Payer.Openid == "" {
		return orderId, false, errors.New("微信回调用户ID为空")
	}

	if transactionInfo.OutTradeNo == "" {
		return orderId, false, errors.New("微信回调订单号为空")
	}

	// 创建订单 并设置成功
	orderId, err = orderService.PaymentSuccessCreateOrder(model.OrderPayTypeWechat, transactionInfo)
	if err != nil {
		return orderId, false, err
	}

	return orderId, false, nil
}

// WriteWebHookLog 写入回调日志
func (l *WeChatPayLogic) WriteWebHookLog(notifyReq *wechat.V3NotifyReq, decryptResult *wechat.V3DecryptPayResult) {
	webHookLogService := service.NewWebHookLogService(l.ctx, l.db)
	callbackParm, _ := json.Marshal(notifyReq)
	result, _ := json.Marshal(decryptResult)
	webHookLogService.CreteWebHookLog(notifyReq.Id, decryptResult.TransactionId,
		string(callbackParm), string(result), model.WebHookCallbackSourceWeChat)
}
