package payment

import (
	"errors"
	"fmt"

	"ohayo/internal/common/consts"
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
}

// NewPayFactory
// @Description:
// @param platform
// @since 2024-05-15 15:36:23
func NewPayFactory(payType int, packageName string) (Pay, error) {
	switch payType {
	case consts.PayTypeApple:
		return NewApplePay(packageName)
	case consts.PayTypeGoogle:
		return NewGooglePay(packageName)
	}

	return nil, errors.New(fmt.Sprintf("支付方式错误:%d", payType))
}
