package payment

import (
	"context"
	"crypto/rsa"
	"fmt"
	"net/http"

	"ohayo/internal/common/consts"

	wechat "github.com/go-pay/gopay/wechat/v3"
)

/**
@Description:
@Author: MingQun Zhang
@Date: 2023/3/7
**/

type PaymentInfo struct {
	UserId                string  `json:"user_id"`
	ProductId             string  `json:"product_id"`
	Currency              string  `json:"currency"`
	Price                 float64 `json:"price"`
	ExpiresDate           int     `json:"expires_date"`
	EffectiveDate         int     `json:"effective_date"`
	PurchaseDate          int     `json:"purchase_date"`
	UserCancelDate        int     `json:"user_cancel_date"`
	TransactionId         string  `json:"transaction_id"`
	OriginalTransactionId string  `json:"original_transaction_id"`
	PaymentSource         int     `json:"payment_source"`
	PackageName           string  `json:"package_name"`
	Token                 string  `json:"token"`
	LinkedToken           string  `json:"linked_token"`
	DeveloperPayload      string  `json:"developer_payload"`
}

type ThirdOrderInfo struct {
	TransactionId    string `json:"transaction_id"`
	PackageName      string `json:"package_name"`
	Token            string `json:"token"`
	ProductId        string `json:"product_id"`
	IsSubscribe      bool   `json:"is_subscribe"`
	DeveloperPayload string `json:"developer_payload"`
}

// Pay
// @Description:
// @since 2025-05-07 10:46:36
type Pay interface {
	// CheckPayment 检查支付结果 支付结果、关联用户号
	CheckPayment(orderInfo ThirdOrderInfo) (isSuccess bool, paymentInfo PaymentInfo, err error)
	CheckSubscribeStatus(orderInfo ThirdOrderInfo) (isEffect bool, isRetry bool, isPaused bool, err error)
	EnsureConsumeProduct(orderInfo ThirdOrderInfo) error
	AckSubscribeProduct(orderInfo ThirdOrderInfo) error
	LookUpOrder(orderId string) (isValid bool, paymentList []*PaymentInfo, err error)
	CreateJsapiOrder(ctx context.Context, orderInfo *WechatOrderInfo) (prepayId string, err error)
	ParseNotify(ctx context.Context, req *http.Request) (notifyReq *wechat.V3NotifyReq, err error)
	WxPublicKeyMap() map[string]*rsa.PublicKey
	GetWechatPayConfig() WechatPayConfig
}

// NewPayFactory
// @Description:
// @param platform
// @since 2024-05-15 15:36:23
func NewPayFactory(payType int) (Pay, error) {
	switch payType {
	case consts.OrderPayTypeWechat:
		return NewWechatPay()
	}

	return nil, fmt.Errorf("支付方式错误:%d", payType)
}
