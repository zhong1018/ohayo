package payment

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"ohayo/internal/model"
	"ohayo/pkg/feishu_msg"

	"github.com/go-pay/gopay/apple"
	_ "github.com/go-pay/gopay/mapple"
	"github.com/golang-module/carbon/v2"
	"github.com/gookit/config/v2"
	"github.com/shopspring/decimal"
)

type ApplePay struct {
	ProdClient    *apple.Client
	SandBoxClient *apple.Client
}

type AppleConfig struct {
	Iss        string `mapstructure:"iss"`
	Bid        string `mapstructure:"bid"`
	Kid        string `mapstructure:"kid"`
	PrivateKey string `mapstructure:"private_key"`
}

var applePayOnce sync.Once
var applePayConfigMap map[string]AppleConfig

// NewPayPal
// @Description:
// @return *PaypalPay
// @return error
// @since 2023-03-24 14:34:33
func NewApplePay(packageName string) (*ApplePay, error) {
	// 初始化配置
	applePayOnce.Do(func() {
		applePayConfigMap = make(map[string]AppleConfig)
		err := config.BindStruct("apple_pay", &applePayConfigMap)
		if err != nil {
			feishu_msg.SendMsg(fmt.Sprintf("初始化苹果支付配置失败: %s", err.Error()))
		}
	})

	if _, found := applePayConfigMap[packageName]; !found {
		return nil, errors.New("ApplePay配置不存在")
	}

	// 初始化配置
	iss := applePayConfigMap[packageName].Iss
	bid := applePayConfigMap[packageName].Bid
	kid := applePayConfigMap[packageName].Kid
	privateKey := applePayConfigMap[packageName].PrivateKey

	// 正式环境客户端
	prodClient, err := apple.NewClient(iss, bid, kid, privateKey, true)
	if err != nil {
		return nil, err
	}

	// 沙盒环境客户端
	sandBoxClient, err := apple.NewClient(iss, bid, kid, privateKey, false)
	if err != nil {
		return nil, err
	}

	return &ApplePay{ProdClient: prodClient, SandBoxClient: sandBoxClient}, nil
}

// 检查支付结果
func (ap *ApplePay) CheckPayment(orderInfo ThirdOrderInfo) (isSuccess bool, paymentInfo PaymentInfo, err error) {
	transactionId := orderInfo.TransactionId
	transactionInfo := &apple.TransactionInfoRsp{}

	// 重试三次
	maxRetry := 3
	for i := 1; i <= maxRetry; i++ {
		transactionInfo, err = ap.ProdClient.GetTransactionInfo(context.Background(), transactionId)
		if err != nil {
			// 触发限速, 等待1秒后重试
			if transactionInfo != nil && transactionInfo.ErrorCode == 4290000 {
				time.Sleep(time.Second)
			} else {
				// 其他错误尝试使用沙盒环境
				transactionInfo, err = ap.SandBoxClient.GetTransactionInfo(context.Background(), transactionId)
			}

			if err != nil && i == maxRetry {
				feishu_msg.SendPayMsg(fmt.Sprintf(`请求Apple-GetTransactionInfo接口失败, transactionId: %s, Error: %s`, transactionId, err.Error()))
				return false, paymentInfo, errors.New(`请求Apple接口失败`)
			}
		}

		if err == nil {
			break
		}
	}

	if transactionInfo == nil {
		return false, paymentInfo, err
	}

	transactionData, err := transactionInfo.DecodeSignedTransaction()
	if err != nil {
		return false, paymentInfo, err
	}

	paymentInfo = PaymentInfo{
		UserId:                transactionData.AppAccountToken,
		ProductId:             transactionData.ProductId,
		Currency:              transactionData.Currency,
		Price:                 decimal.NewFromInt(transactionData.Price).Div(decimal.NewFromInt(1000)).Round(2).InexactFloat64(),
		ExpiresDate:           int(carbon.CreateFromTimestampMilli(transactionData.ExpiresDate).Timestamp()),
		PurchaseDate:          int(carbon.CreateFromTimestampMilli(transactionData.PurchaseDate).Timestamp()),
		TransactionId:         transactionData.TransactionId,
		OriginalTransactionId: transactionData.OriginalTransactionId,
		PaymentSource:         model.OrderPayTypeApple,
		PackageName:           transactionData.BundleId,
		Token:                 transactionData.TransactionId,
	}

	return true, paymentInfo, nil
}

// 检查当前订阅状态
func (ap *ApplePay) CheckSubscribeStatus(orderInfo ThirdOrderInfo) (isEffect bool, isRetry bool, isPaused bool, err error) {
	transactionId := orderInfo.TransactionId
	subscriptionList := &apple.AllSubscriptionStatusesRsp{}

	// 重试三次
	maxRetry := 3
	for i := 1; i <= maxRetry; i++ {
		subscriptionList, err = ap.ProdClient.GetAllSubscriptionStatuses(context.Background(), transactionId)
		if err != nil {
			// 触发限速, 等待1秒后重试
			if subscriptionList != nil && subscriptionList.ErrorCode == 4290000 {
				time.Sleep(time.Second)
			} else {
				// 其他错误尝试使用沙盒环境
				subscriptionList, err = ap.SandBoxClient.GetAllSubscriptionStatuses(context.Background(), transactionId)
			}

			if err != nil && i == maxRetry {
				feishu_msg.SendPayMsg(fmt.Sprintf(`请求Apple-GetAllSubscriptionStatuses接口失败, transactionId: %s, , Error: %s`, transactionId, err.Error()))
				return true, false, false, errors.New(`请求Apple接口失败`)
			}
		}

		if err == nil {
			break
		}
	}

	if subscriptionList != nil && len(subscriptionList.Data) != 0 {
		for _, subscription := range subscriptionList.Data {
			for _, lastTransaction := range subscription.LastTransactions {
				// 订阅生效中
				if lastTransaction.Status == 1 {
					return true, false, false, nil
				}

				// 订阅计费重试期/宽限期
				if lastTransaction.Status == 3 || lastTransaction.Status == 4 {
					return false, true, false, nil
				}
			}
		}
	}

	// 默认为过期且不重试
	return false, false, false, nil
}

// EnsureConsumeProduct 确认消耗商品
func (ap *ApplePay) EnsureConsumeProduct(orderInfo ThirdOrderInfo) error {
	// Apple Pay 不用处理
	return nil
}

// AckSubscribeProduct Ack订阅商品
func (ap *ApplePay) AckSubscribeProduct(orderInfo ThirdOrderInfo) error {
	// Apple Pay 不用处理
	return nil
}

func (ap *ApplePay) LookUpOrder(orderId string) (isValid bool, paymentList []*PaymentInfo, err error) {
	lookUpOrderInfo := &apple.LookUpOrderIdRsp{}

	// 重试三次
	maxRetry := 3
	for i := 1; i <= maxRetry; i++ {
		lookUpOrderInfo, err = ap.ProdClient.LookUpOrderId(context.Background(), orderId)
		if err != nil {
			// 触发限速, 等待1秒后重试
			if lookUpOrderInfo != nil && lookUpOrderInfo.ErrorCode == 4290000 {
				time.Sleep(time.Second)
			} else {
				// 其他错误尝试使用沙盒环境
				lookUpOrderInfo, err = ap.SandBoxClient.LookUpOrderId(context.Background(), orderId)
			}

			if err != nil && i == maxRetry {
				feishu_msg.SendPayMsg(fmt.Sprintf(`请求Apple-LookUpOrderId接口失败, orderId: %s, Error: %s`, orderId, err.Error()))
				return false, paymentList, errors.New(`请求Apple接口失败`)
			}
		}

		if err == nil {
			break
		}
	}

	// 无效订单
	if lookUpOrderInfo == nil || lookUpOrderInfo.Status == 1 {
		return false, paymentList, nil
	}

	// 解析交易信息
	for _, signedTransactions := range lookUpOrderInfo.SignedTransactions {
		transactionData, err := signedTransactions.DecodeSignedTransaction()
		if err != nil {
			return false, paymentList, err
		}

		paymentList = append(paymentList, &PaymentInfo{
			UserId:                transactionData.AppAccountToken,
			ProductId:             transactionData.ProductId,
			Currency:              transactionData.Currency,
			Price:                 decimal.NewFromInt(transactionData.Price).Div(decimal.NewFromInt(1000)).Round(2).InexactFloat64(),
			ExpiresDate:           int(carbon.CreateFromTimestampMilli(transactionData.ExpiresDate).Timestamp()),
			PurchaseDate:          int(carbon.CreateFromTimestampMilli(transactionData.PurchaseDate).Timestamp()),
			TransactionId:         transactionData.TransactionId,
			OriginalTransactionId: transactionData.OriginalTransactionId,
			PaymentSource:         model.OrderPayTypeApple,
			PackageName:           transactionData.BundleId,
			Token:                 transactionData.TransactionId,
		})
	}

	return true, paymentList, nil
}
