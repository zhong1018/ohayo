package mapp

import (
	"context"
	"fmt"
	"io"
	"net/http"

	cache "ohayo/internal/cache/mapp"
	"ohayo/internal/common/global"
	"ohayo/internal/factory/payment"
	"ohayo/internal/logic/mapp/callback"
	"ohayo/internal/model"
	"ohayo/pkg/feishu_msg"
	"ohayo/pkg/wslogger"

	"github.com/gin-gonic/gin"
	"github.com/golang-module/carbon/v2"
	"gorm.io/gorm"
)

// 微信支付回调处理
// @Author zhongyulin
// @Date 2024/05/07

// WeChatPayCallback
// @Summary 处理苹果支付回调
// @Description 处理来自App Store的支付通知回调，包括一次性购买、订阅和退款通知
// @Tags 支付回调
// @Accept json
// @Produce plain
// @Param notification body string true "App Store Server通知的原始JSON数据"
// @Success 200 {string} string "处理成功"
// @Failure 400 {string} string "处理失败"
// @Router /callback/WeChat/pay [post]
// @since 2024-05-07 11:30:29
func WeChatPayCallback(ctx *gin.Context) {

	httpReq := ctx.Request

	startTime := carbon.Now().TimestampMilli()
	notificationUUID, err := handleCallback(ctx, httpReq)

	// 计算一下执行时间
	endTime := carbon.Now().TimestampMilli()
	execTime := float64(endTime-startTime) / 1000

	if err != nil {
		errMsg := fmt.Sprintf("[%s]WeChat Pay回调处理异常:%s, 处理耗时%v秒", notificationUUID, err.Error(), execTime)
		b, _ := io.ReadAll(httpReq.Body)
		wslogger.Debugf("%s; 请求内容: %s", errMsg, string(b))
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

func handleCallback(ctx context.Context, httpReq *http.Request) (string, error) {

	// 不存在或过期，创建新记录
	wxPayCli, err := payment.NewPayFactory(model.OrderPayTypeWechat)
	if err != nil {
		return "", err
	}

	notifyReq, err := wxPayCli.ParseNotify(ctx, httpReq)
	if err != nil {
		return "", err
	}

	// 获取交易处理锁 WeChat使用用户粒度锁
	cache.NewUserPaymentCache(ctx).GetTransactionHandleLock(model.OrderPayTypeWechat, notifyReq.Id)
	defer cache.NewUserPaymentCache(ctx).DelTransactionHandleLock(model.OrderPayTypeWechat, notifyReq.Id)
	switch notifyReq.EventType {
	case "TRANSACTION.SUCCESS": // 一次性购买(消耗性、非消耗性或非续订订阅)
		err = notifyReq.VerifySignByPKMap(wxPayCli.WxPublicKeyMap())
		if err != nil {
			return "", err
		}

		decryptResult, err := notifyReq.DecryptPayCipherText(wxPayCli.GetWechatPayConfig().APIv3Key)
		if err != nil {
			return "", err
		}
		err = global.DB.Transaction(func(tx *gorm.DB) error {
			logic := callback.NewWeChatPayLogic(ctx, tx, notifyReq.EventType)
			return logic.OneTimeCharge(decryptResult)
		})
		if err != nil {
			go callback.NewWeChatPayLogic(ctx, global.DB, notifyReq.EventType).WriteWebHookLog(notifyReq, decryptResult)
		}
	default:
		return "", fmt.Errorf("不支持的通知类型:%s", notifyReq.EventType)
	}

	return notifyReq.Id, err
}
