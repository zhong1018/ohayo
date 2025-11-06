package adjust

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"ohayo/internal/common/global"
	"ohayo/pkg/env"

	"github.com/go-resty/resty/v2"
)

const s2sUrl = "https://s2s.adjust.com/event"

// IdentUser
// @Description:
type S2SClient struct {
	ctx  context.Context
	conf *Config
}

type s2sResult struct {
	Error  string `json:"error"`
	Status string `json:"status"`
}

// S2S
// @Description:
// @receiver f
// @return *S2SClient
// @since 2025-05-20 15:17:45
func (f *AdjustClient) S2S() *S2SClient {
	s2sClient := &S2SClient{
		ctx:  f.Context(),
		conf: f.GetConfig(),
	}

	return s2sClient
}

// RevenueEvent
// @Description: 上报收入事件
// @receiver a
// @param adid
// @param transactionId
// @param currency
// @param amount
// @param thirdProductId
// @param createdAtUnix
// @param userIP
// @param userAgent
// @return error
// @since 2025-06-24 14:44:57
func (a *S2SClient) RevenueEvent(adid, transactionId, currency string, amount float64, thirdProductId string, createdAtUnix int64, userIP, userAgent string) error {

	// 固定为这个类型
	eventToken := a.conf.EventToken["revenue"]
	if eventToken == "" {
		return nil
	}

	callBackParams := map[string]string{
		"transaction_id":  transactionId,
		"product_id":      thirdProductId,
		"registered_days": time.Now().Format("2006-01-02 15:04"),
	}

	params := map[string]string{
		"adid":             adid,
		"revenue":          fmt.Sprintf("%.2f", amount),
		"currency":         currency,
		"deduplication_id": transactionId,
	}

	// 事件时间大于0才传
	if createdAtUnix > 0 {
		params["created_at_unix"] = strconv.Itoa(int(createdAtUnix))
	}

	// userIP不为空才传
	if userIP != "" {
		params["ip_address"] = userIP
	}

	// userAgent不为空才传
	if userAgent != "" {
		params["user_agent"] = url.QueryEscape(userAgent)
	}

	err := a.reportEvent(eventToken, params, callBackParams)

	return err
}

// reportEvent
// @Description: 上报事件
// @receiver a
// @param eventToken
// @param params
// @param callBackParams
// @return error
// @since 2025-05-20 14:49:37
func (a *S2SClient) reportEvent(eventToken string, params, callBackParams map[string]string) error {

	// 获取app Token
	appToken := a.conf.AppToken
	if appToken == "" || eventToken == "" {
		return fmt.Errorf("app_token、event_token不能为空")
	}

	// 设置环境
	environment := "sandbox"
	if env.IsRelease(global.Env) {
		environment = "production"
	}

	params["environment"] = environment
	params["app_token"] = appToken
	params["event_token"] = eventToken
	params["s2s"] = "1"

	// 附带callback参数
	if len(callBackParams) > 0 {
		// 转为 JSON
		jsonBytes, _ := json.Marshal(callBackParams)
		params["callback_params"] = string(jsonBytes)
	}

	// 发送请求
	client := resty.New().SetRetryCount(3).SetRetryWaitTime(time.Second * time.Duration(2)).AddRetryAfterErrorCondition()
	resp, err := client.R().SetContext(a.ctx).
		SetHeader("Content-Type", "application/x-www-form-urlencoded").
		SetFormData(params).
		Post(s2sUrl)
	if err != nil {
		return err
	}

	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf("Adjust ReportEvent请求失败 状态码:%d, 请求内容%v, 返回内容%s", resp.StatusCode(), params, string(resp.Body()))
	}

	return nil
}
