package mapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	cache "ohayo/internal/cache/app"
	"ohayo/internal/common/global"
	"ohayo/internal/logic/mapp/callback"
	"ohayo/internal/model"
	"ohayo/internal/service"
	"ohayo/pkg/feishu_msg"
	"ohayo/pkg/wslogger"

	"github.com/gin-gonic/gin"
	"github.com/go-pay/gopay/apple"
	"github.com/golang-module/carbon/v2"
	"github.com/gookit/config/v2"
	"gorm.io/gorm"
)

// 苹果支付回调处理
// @Author MingQun Zhang
// @Date 2024/05/07

// ApplePayCallback
// @Summary 处理苹果支付回调
// @Description 处理来自App Store的支付通知回调，包括一次性购买、订阅和退款通知
// @Tags 支付回调
// @Accept json
// @Produce plain
// @Param notification body string true "App Store Server通知的原始JSON数据"
// @Success 200 {string} string "处理成功"
// @Failure 400 {string} string "处理失败"
// @Router /callback/apple/pay [post]
// @since 2024-05-07 11:30:29
func ApplePayCallback(ctx *gin.Context) {

	httpReq := ctx.Request

	var bodyBytes []byte
	if httpReq.Body == nil {
		ctx.String(http.StatusOK, "")
		return
	}

	bodyBytes, _ = io.ReadAll(httpReq.Body)
	httpReq.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	startTime := carbon.Now().TimestampMilli()

	notificationUUID, err := handleCallback(ctx, bodyBytes)

	// 计算一下执行时间
	endTime := carbon.Now().TimestampMilli()
	execTime := float64(endTime-startTime) / 1000

	if err != nil {
		errMsg := fmt.Sprintf("[%s]Apple Pay回调处理异常:%s, 处理耗时%v秒", notificationUUID, err.Error(), execTime)
		wslogger.Debugf("%s; 请求内容: %s", errMsg, string(bodyBytes))
		feishu_msg.SendPayMsg(errMsg)

		// 订单或者用户不存在的 再回调也有问题. 通知一下就可以 直接返回成功
		if err.Error() == "订单不存在" || err.Error() == "用户不存在" {
			ctx.String(http.StatusOK, "")
			return
		}

		ctx.String(http.StatusBadRequest, "")
		return
	}

	ctx.String(http.StatusOK, "")
	return
}

func handleCallback(ctx context.Context, bodyBytes []byte) (string, error) {

	var err error

	notificationV2Req := &apple.NotificationV2Req{}
	err = json.Unmarshal(bodyBytes, notificationV2Req)
	if err != nil {
		return "", err
	}

	// 解析 signedPayload
	payload, err := apple.DecodeSignedPayload(notificationV2Req.SignedPayload)
	if err != nil {
		return "", err
	}

	notificationUUID := payload.NotificationUUID
	notificationType := payload.NotificationType
	notificationSubtype := payload.Subtype

	// 解析transactionInfo
	transactionInfo, err := payload.DecodeTransactionInfo()
	if err != nil {
		return notificationUUID, err
	}

	// 验证交易是否正确
	configMap := config.StringMap(`apple_pay`)
	if _, found := configMap[transactionInfo.BundleId]; !found {
		return notificationUUID, errors.New("BundleId与配置不一致")
	}

	transactionId := transactionInfo.TransactionId

	// 获取交易处理锁 APPLE使用用户粒度锁
	cache.NewUserPaymentCache(ctx).GetTransactionHandleLock(model.OrderPayTypeApple, transactionInfo.AppAccountToken)
	defer cache.NewUserPaymentCache(ctx).DelTransactionHandleLock(model.OrderPayTypeApple, transactionInfo.AppAccountToken)

	switch notificationType {
	case apple.NotificationTypeV2Refund: // 退款
		err = global.DB.Transaction(func(tx *gorm.DB) error {
			logic := callback.NewApplePayLogic(ctx, tx, notificationSubtype)
			return logic.Refund(transactionInfo)
		})
	case "ONE_TIME_CHARGE": // 一次性购买(消耗性、非消耗性或非续订订阅)
		err = global.DB.Transaction(func(tx *gorm.DB) error {
			logic := callback.NewApplePayLogic(ctx, tx, notificationSubtype)
			return logic.OneTimeCharge(transactionInfo)
		})
	default:
		return notificationUUID, nil
	}

	// 写一下webhook回调记录
	go func() {
		// 解析renewalInfo 这边只是为了保存renewalInfo,暂时没作用
		renewalInfoJson := []byte("{}")
		if payload.Data.SignedRenewalInfo != "" {
			renewalInfo, _ := payload.DecodeRenewalInfo()
			renewalInfoJson, _ = json.Marshal(renewalInfo)
		}

		transactionInfoJson, _ := json.Marshal(transactionInfo)

		// 清空加密字符串
		payload.Data.SignedRenewalInfo = ""
		payload.Data.SignedTransactionInfo = ""
		payloadJson, _ := json.Marshal(payload)

		_ = service.NewWebHookLogService(ctx, global.DB).CreteWebHookLog(
			payload.NotificationUUID,
			transactionId,
			string(payloadJson),
			fmt.Sprintf("{\"renewalInfo\":%s,\"transactionInfo\":%s}", string(renewalInfoJson), string(transactionInfoJson)),
			model.WebHookCallbackSourceApple,
		)
	}()

	return notificationUUID, err
}
