package payment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"ohayo/internal/model"
	"ohayo/pkg/feishu_msg"
	"ohayo/pkg/utils"

	"github.com/awa/go-iap/playstore"
	"github.com/gookit/config/v2"
	"github.com/shopspring/decimal"
	"google.golang.org/api/androidpublisher/v3"
)

type GooglePayConfig struct {
	Type                    string `mapstructure:"type" json:"type"`
	ProjectId               string `mapstructure:"project_id" json:"project_id"`
	PrivateKeyId            string `mapstructure:"private_key_id" json:"private_key_id"`
	PrivateKey              string `mapstructure:"private_key" json:"private_key"`
	ClientEmail             string `mapstructure:"client_email" json:"client_email"`
	ClientId                string `mapstructure:"client_id" json:"client_id"`
	AuthUri                 string `mapstructure:"auth_uri" json:"auth_uri"`
	TokenUri                string `mapstructure:"token_uri" json:"token_uri"`
	AuthProviderX509CertUrl string `mapstructure:"auth_provider_x509_cert_url" json:"auth_provider_x509_cert_url"`
	ClientX509CertUrl       string `mapstructure:"client_x509_cert_url" json:"client_x509_cert_url"`
	UniverseDomain          string `mapstructure:"universe_domain" json:"universe_domain"`
}

type GooglePay struct {
	Client *playstore.Client
}

var googlePayOnce sync.Once
var googlePayConfigMap map[string]GooglePayConfig

func NewGooglePay(packageName string) (*GooglePay, error) {
	// 初始化配置
	googlePayOnce.Do(func() {
		googlePayConfigMap = make(map[string]GooglePayConfig)
		err := config.BindStruct("google_pay", &googlePayConfigMap)
		if err != nil {
			feishu_msg.SendMsg(fmt.Sprintf("初始化谷歌支付配置失败: %s", err.Error()))
		}
	})

	if _, found := googlePayConfigMap[packageName]; !found {
		return nil, errors.New("googlePay配置不存在")
	}

	jsonByte, _ := json.Marshal(googlePayConfigMap[packageName])

	client, err := playstore.New(jsonByte)
	if err != nil {
		return nil, err
	}

	return &GooglePay{Client: client}, nil
}

// CheckPayment 检查支付结果
func (gp *GooglePay) CheckPayment(orderInfo ThirdOrderInfo) (isSuccess bool, paymentInfo PaymentInfo, err error) {

	if orderInfo.IsSubscribe {
		return gp.verifySubscription(orderInfo)
	}

	return gp.verifyProduct(orderInfo)
}

func (gp *GooglePay) verifyProduct(orderInfo ThirdOrderInfo) (isSuccess bool, paymentInfo PaymentInfo, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	productPurchase := &androidpublisher.ProductPurchase{}
	// 重试三次
	maxRetry := 3
	for i := 1; i <= maxRetry; i++ {
		// 获取订单信息
		productPurchase, err = gp.Client.VerifyProduct(ctx, orderInfo.PackageName, orderInfo.ProductId, orderInfo.Token)
		if err != nil && i == maxRetry {
			feishu_msg.SendPayMsg(fmt.Sprintf(`请求Google-VerifyProduct, orderInfo: %+v, ErrorMsg: %+v`, orderInfo, err))
			return false, paymentInfo, errors.New(`请求Google接口失败`)
		}

		if err == nil {
			break
		}
	}

	// 0。已购买 1. 已取消 2. 等待中
	if productPurchase == nil || productPurchase.PurchaseState != 0 {
		return false, paymentInfo, err
	}

	// 获取支付币种和金额
	var currency string
	var price float64
	// 获取谷歌订单信息
	gpOrderInfo, err := gp.Client.GetOrder(ctx, orderInfo.PackageName, productPurchase.OrderId)
	if err == nil {
		currency = gpOrderInfo.Total.CurrencyCode
		price = decimal.NewFromInt(gpOrderInfo.Total.Nanos).Div(decimal.NewFromInt(1000000000)).Add(decimal.NewFromInt(gpOrderInfo.Total.Units)).Round(2).InexactFloat64()
	}

	paymentInfo = PaymentInfo{
		UserId:                productPurchase.ObfuscatedExternalAccountId,
		ProductId:             orderInfo.ProductId,
		TransactionId:         productPurchase.OrderId,
		OriginalTransactionId: utils.GetGoogleOriginOrderId(productPurchase.OrderId),
		PurchaseDate:          int(productPurchase.PurchaseTimeMillis / 1000),
		PaymentSource:         model.OrderPayTypeGoogle,
		PackageName:           orderInfo.PackageName,
		Token:                 orderInfo.Token,
		Currency:              currency,
		Price:                 price,
	}

	return true, paymentInfo, nil
}

func (gp *GooglePay) verifySubscription(orderInfo ThirdOrderInfo) (isSuccess bool, paymentInfo PaymentInfo, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	subscriptionPurchase := &androidpublisher.SubscriptionPurchase{}

	// 重试三次
	maxRetry := 3
	for i := 1; i <= maxRetry; i++ {
		subscriptionPurchase, err = gp.Client.VerifySubscription(ctx, orderInfo.PackageName, orderInfo.ProductId, orderInfo.Token)
		if err != nil && i == maxRetry {
			feishu_msg.SendPayMsg(fmt.Sprintf(`请求Google-VerifySubscription接口失败, orderInfo: %+v, ErrorMsg: %+v`, orderInfo, err))
			return false, paymentInfo, errors.New(`请求Google接口失败`)
		}

		if err == nil {
			break
		}
	}

	if subscriptionPurchase == nil || subscriptionPurchase.PaymentState == nil || *subscriptionPurchase.PaymentState != 1 {
		return false, paymentInfo, err
	}

	// 推断本次支付时间
	subscriptionCycle := gp.getSubscriptionCycle(subscriptionPurchase.OrderId)
	cycleTimeMillis := subscriptionPurchase.ExpiryTimeMillis - subscriptionPurchase.StartTimeMillis
	avgTimeMillis := decimal.NewFromInt(cycleTimeMillis).Div(decimal.NewFromInt(int64(subscriptionCycle))).Floor().IntPart()

	paymentInfo = PaymentInfo{
		UserId:                subscriptionPurchase.ObfuscatedExternalAccountId,
		ProductId:             orderInfo.ProductId,
		TransactionId:         subscriptionPurchase.OrderId,
		OriginalTransactionId: utils.GetGoogleOriginOrderId(subscriptionPurchase.OrderId),
		Currency:              subscriptionPurchase.PriceCurrencyCode,
		Price:                 float64(subscriptionPurchase.PriceAmountMicros) / 1000000,
		ExpiresDate:           int(subscriptionPurchase.ExpiryTimeMillis / 1000),
		EffectiveDate:         int(subscriptionPurchase.StartTimeMillis / 1000),
		PurchaseDate:          int((subscriptionPurchase.ExpiryTimeMillis - avgTimeMillis) / 1000),
		PaymentSource:         model.OrderPayTypeGoogle,
		PackageName:           orderInfo.PackageName,
		Token:                 orderInfo.Token,
		LinkedToken:           subscriptionPurchase.LinkedPurchaseToken,
		DeveloperPayload:      subscriptionPurchase.DeveloperPayload,
	}

	return true, paymentInfo, nil
}

// 根据OrderId推断当前订阅周期
func (gp *GooglePay) getSubscriptionCycle(orderId string) int {
	if strings.Contains(orderId, "..") {
		parts := strings.Split(orderId, "..")
		if len(parts) > 1 {
			count, _ := strconv.Atoi(parts[1])
			return count + 2
		}
	}

	return 1
}

// CheckSubscribeStatus 检查订阅状态
func (gp *GooglePay) CheckSubscribeStatus(orderInfo ThirdOrderInfo) (isEffect bool, isRetry bool, isPaused bool, err error) {

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	subscriptionPurchase := &androidpublisher.SubscriptionPurchaseV2{}

	// 重试三次
	maxRetry := 3
	for i := 1; i <= maxRetry; i++ {
		subscriptionPurchase, err = gp.Client.VerifySubscriptionV2(ctx, orderInfo.PackageName, orderInfo.Token)
		if err != nil && i == maxRetry {
			feishu_msg.SendPayMsg(fmt.Sprintf(`[%s]请求Google-CheckSubscribeStatus接口失败, orderInfo: %+v, ErrorMsg: %+v`, orderInfo.PackageName, orderInfo, err))
			return true, false, false, errors.New(`请求Google接口失败`)
		}

		if err == nil {
			break
		}
	}

	if subscriptionPurchase != nil {
		// 订阅生效中或取消续订但未到期
		if subscriptionPurchase.SubscriptionState == "SUBSCRIPTION_STATE_ACTIVE" || subscriptionPurchase.SubscriptionState == "SUBSCRIPTION_STATE_CANCELED" {
			return true, false, false, nil
		}

		// 订阅暂停
		if subscriptionPurchase.SubscriptionState == "SUBSCRIPTION_STATE_PAUSED" || subscriptionPurchase.SubscriptionState == "SUBSCRIPTION_STATE_ON_HOLD" {
			return false, false, true, nil
		}
	}

	// 默认过期且不重试
	return false, false, false, nil
}

// EnsureConsumeProduct 确认消耗商品
func (gp *GooglePay) EnsureConsumeProduct(orderInfo ThirdOrderInfo) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var err error
	// 重试三次
	maxRetry := 3
	for i := 1; i <= maxRetry; i++ {
		err = gp.Client.ConsumeProduct(ctx, orderInfo.PackageName, orderInfo.ProductId, orderInfo.Token)
		if err != nil && i == maxRetry {
			feishu_msg.SendPayMsg(fmt.Sprintf(`[%s]请求Google-ConsumeProduct, orderInfo: %+v, ErrorMsg: %+v`, orderInfo.PackageName, orderInfo, err))
			return errors.New(`请求Google接口失败`)
		}

		if err == nil {
			break
		}
	}

	return nil
}

// AckSubscribeProduct Ack订阅商品
func (gp *GooglePay) AckSubscribeProduct(orderInfo ThirdOrderInfo) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var err error
	// 重试三次
	maxRetry := 3
	for i := 1; i <= maxRetry; i++ {
		err = gp.Client.AcknowledgeSubscription(ctx, orderInfo.PackageName, orderInfo.ProductId, orderInfo.Token, &androidpublisher.SubscriptionPurchasesAcknowledgeRequest{
			DeveloperPayload: orderInfo.DeveloperPayload,
		})
		if err != nil && i == maxRetry {
			feishu_msg.SendPayMsg(fmt.Sprintf(`[%s]请求Google-AcknowledgeSubscription, orderInfo: %+v, ErrorMsg: %+v`, orderInfo.PackageName, orderInfo, err))
			return errors.New(`请求Google接口失败`)
		}

		if err == nil {
			break
		}
	}

	return nil
}

// 检查订单
func (gp *GooglePay) LookUpOrder(orderId string) (isValid bool, paymentList []*PaymentInfo, err error) {
	return false, paymentList, err
}
