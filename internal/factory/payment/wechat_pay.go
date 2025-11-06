package payment

import (
	"context"
	"crypto/rsa"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"ohayo/internal/model"
	"ohayo/pkg/feishu_msg"
	"ohayo/pkg/utils"

	"github.com/go-pay/gopay"
	wechat "github.com/go-pay/gopay/wechat/v3"
	"github.com/gookit/config/v2"
)

// WechatPayConfig 微信支付配置
type WechatPayConfig struct {
	AppID      string `mapstructure:"app_id" json:"app_id"`           // 应用ID
	MchID      string `mapstructure:"mch_id" json:"mch_id"`           // 商户号
	SerialNo   string `mapstructure:"serial_no" json:"serial_no"`     // 商户证书序列号
	PrivateKey string `mapstructure:"private_key" json:"private_key"` // 商户私钥
	APIv3Key   string `mapstructure:"apiv3_key" json:"apiv3_key"`     // APIv3密钥
	NotifyURL  string `mapstructure:"notify_url" json:"notify_url"`   // 支付回调通知地址
}

// WechatPay 微信支付实现
type WechatPay struct {
	Client *wechat.ClientV3
	Config WechatPayConfig
}

var wechatPayOnce sync.Once
var wxConfig = WechatPayConfig{}

// NewWechatPay 创建微信支付客户端
func NewWechatPay() (*WechatPay, error) {
	// 初始化配置
	wechatPayOnce.Do(func() {
		err := config.BindStruct("wechat_pay", &wxConfig)
		if err != nil {
			feishu_msg.SendMsg(fmt.Sprintf("初始化微信支付配置失败: %s", err.Error()))
		}
	})
	// 初始化微信支付客户端
	client, err := wechat.NewClientV3(wxConfig.MchID, wxConfig.SerialNo, wxConfig.APIv3Key, wxConfig.PrivateKey)
	if err != nil {
		feishu_msg.SendMsg(fmt.Sprintf("初始化微信支付客户端失败: %s", err.Error()))
		return nil, errors.New("初始化微信支付客户端失败")
	}

	return &WechatPay{
		Client: client,
		Config: wxConfig,
	}, nil
}

func (ws *WechatPay) GetWechatPayConfig() WechatPayConfig {
	return ws.Config
}

func (ws *WechatPay) WxPublicKeyMap() map[string]*rsa.PublicKey {
	return ws.Client.WxPublicKeyMap()
}

// CreateJsapiOrder 创建JSAPI支付订单
func (wp *WechatPay) CreateJsapiOrder(ctx context.Context, orderInfo *WechatOrderInfo) (string, error) {
	// 创建JSAPI下单参数
	bm := make(gopay.BodyMap)
	bm.Set("appid", wp.Config.AppID)
	bm.Set("mchid", wp.Config.MchID)
	bm.Set("description", orderInfo.Description)
	bm.Set("out_trade_no", orderInfo.OutTradeNo)
	bm.Set("notify_url", wp.Config.NotifyURL)

	// 订单金额
	bm.SetBodyMap("amount", func(bm gopay.BodyMap) {
		bm.Set("total", orderInfo.Amount)
		bm.Set("currency", "CNY")
	})

	// 支付者信息
	bm.SetBodyMap("payer", func(bm gopay.BodyMap) {
		bm.Set("openid", orderInfo.OpenID)
	})

	// 附加数据
	if orderInfo.Attach != "" {
		bm.Set("attach", orderInfo.Attach)
	}

	// 设置过期时间
	if orderInfo.TimeExpire > 0 {
		timeExpire := time.Unix(int64(orderInfo.TimeExpire), 0).Format(time.RFC3339)
		bm.Set("time_expire", timeExpire)
	}

	// 调用微信支付JSAPI下单接口
	wxRsp, err := wp.Client.V3TransactionJsapi(ctx, bm)
	if err != nil {
		feishu_msg.SendPayMsg(fmt.Sprintf(`请求微信支付JSAPI下单接口失败, orderInfo: %v, ErrorMsg: %v`, orderInfo, err))
		return "", fmt.Errorf("请求微信支付JSAPI下单接口失败: %v", err)
	}
	if wxRsp.Code != 200 {
		feishu_msg.SendPayMsg(fmt.Sprintf(`请求微信支付JSAPI下单接口失败, Code: %v, orderInfo: %v, ErrorMsg: %v`, wxRsp.Code, orderInfo, wxRsp.ErrResponse))
		return "", fmt.Errorf("请求微信支付JSAPI下单接口失败: %v", wxRsp.ErrResponse)
	}

	return wxRsp.Response.PrepayId, err
}

// ParseNotify 解析支付结果通知
func (wp *WechatPay) ParseNotify(ctx context.Context, req *http.Request) (notifyReq *wechat.V3NotifyReq, err error) {
	return wechat.V3ParseNotify(req)
}

// WechatOrderInfo 微信支付订单信息
type WechatOrderInfo struct {
	OutTradeNo  string `json:"out_trade_no"` // 商户订单号
	Description string `json:"description"`  // 商品描述
	Amount      int    `json:"amount"`       // 订单金额（分）
	OpenID      string `json:"openid"`       // 用户OpenID
	TimeExpire  int    `json:"time_expire"`  // 过期时间（Unix时间戳）
	Attach      string `json:"attach"`       // 附加数据
}

// CheckPayment 检查支付结果
func (wp *WechatPay) CheckPayment(orderInfo ThirdOrderInfo) (isSuccess bool, paymentInfo PaymentInfo, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// 使用微信支付订单查询接口
	bm := make(gopay.BodyMap)
	bm.Set("mchid", wp.Config.MchID)
	wxRsp, err := wp.Client.V3TransactionQueryOrder(ctx, wechat.OutTradeNo, orderInfo.TransactionId)
	if err != nil {
		return false, paymentInfo, errors.New(`请求微信支付接口失败`)
	}

	// 检查支付状态
	isSuccess = wxRsp.Response.TradeState == "SUCCESS"

	// 提取支付信息
	if isSuccess {
		paymentInfo = PaymentInfo{
			UserId:        orderInfo.DeveloperPayload, // 假设开发者载荷中包含用户ID
			ProductId:     orderInfo.ProductId,
			TransactionId: wxRsp.Response.TransactionId,
			Currency:      wxRsp.Response.Amount.Currency,
			Price:         float64(wxRsp.Response.Amount.Total) / 100, // 转换为元
			PurchaseDate:  utils.DateTimeToTs(wxRsp.Response.SuccessTime),
			PaymentSource: model.OrderPayTypeWechat,
			PackageName:   orderInfo.PackageName,
		}
	}

	return isSuccess, paymentInfo, nil
}

// CheckSubscribeStatus 检查订阅状态（微信支付不支持订阅）
func (wp *WechatPay) CheckSubscribeStatus(orderInfo ThirdOrderInfo) (isEffect bool, isRetry bool, isPaused bool, err error) {
	// 微信支付不支持订阅模式
	return false, false, false, errors.New("微信支付不支持订阅模式")
}

// EnsureConsumeProduct 确认消耗商品（微信支付不需要）
func (wp *WechatPay) EnsureConsumeProduct(orderInfo ThirdOrderInfo) error {
	// 微信支付不需要消耗确认
	return nil
}

// AckSubscribeProduct Ack订阅商品（微信支付不支持）
func (wp *WechatPay) AckSubscribeProduct(orderInfo ThirdOrderInfo) error {
	// 微信支付不支持订阅
	return nil
}

func (wp *WechatPay) LookUpOrder(orderId string) (isValid bool, paymentList []*PaymentInfo, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// 使用微信支付订单查询接口
	bm := make(gopay.BodyMap)
	bm.Set("mchid", wp.Config.MchID)
	wxRsp, err := wp.Client.V3TransactionQueryOrder(ctx, wechat.OutTradeNo, orderId)
	if err != nil {
		feishu_msg.SendPayMsg(fmt.Sprintf(`请求微信支付查询接口失败, orderId: %s, ErrorMsg: %+v`, orderId, err))
		return false, nil, errors.New(`请求微信支付接口失败`)
	}

	// 检查支付状态
	isValid = wxRsp.Response.TradeState == "SUCCESS"

	// 提取支付信息
	if isValid {
		paymentList = []*PaymentInfo{
			{
				UserId:        wxRsp.Response.Payer.Openid, // 假设开发者载荷中包含用户ID
				Currency:      wxRsp.Response.Amount.Currency,
				Price:         float64(wxRsp.Response.Amount.Total) / 100, // 转换为元
				PurchaseDate:  utils.DateTimeToTs(wxRsp.Response.SuccessTime),
				PaymentSource: model.OrderPayTypeWechat,
				TransactionId: wxRsp.Response.TransactionId,
			},
		}
	}

	return isValid, paymentList, nil
}
