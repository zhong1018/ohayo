package wechat

import (
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"ohayo/pkg/wslogger"
	"sort"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
)

const (
	// OAuth相关URL
	oauthURL            = "https://open.weixin.qq.com/connect/oauth2/authorize"
	accessTokenURL      = "https://api.weixin.qq.com/sns/oauth2/access_token"
	userInfoURL         = "https://api.weixin.qq.com/sns/userinfo"
	basicStableTokenURL = "https://api.weixin.qq.com/cgi-bin/stable_token"
	jssdkTicketURL      = "https://api.weixin.qq.com/cgi-bin/ticket/getticket"
)

// IdentUser 微信认证用户
type IdentUser struct {
	ctx    context.Context
	config Config
	client *resty.Client
}

// UserProfile 微信用户信息
type UserProfile struct {
	OpenID     string   `json:"openid"`
	Nickname   string   `json:"nickname"`
	Sex        int      `json:"sex"`
	Province   string   `json:"province"`
	City       string   `json:"city"`
	Country    string   `json:"country"`
	HeadImgURL string   `json:"headimgurl"`
	Privilege  []string `json:"privilege"`
	UnionID    string   `json:"unionid"`
}

// TokenResponse 获取访问令牌响应
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	OpenID       string `json:"openid"`
	Scope        string `json:"scope"`
	UnionID      string `json:"unionid"`
	ErrCode      int    `json:"errcode"`
	ErrMsg       string `json:"errmsg"`
}

// Auth 获取微信认证用户
func (c *WxClient) Auth() *IdentUser {
	client := resty.New()
	client.SetTimeout(10 * time.Second)
	client.SetRetryCount(3)

	return &IdentUser{
		ctx:    c.ctx,
		config: c.config,
		client: client,
	}
}

// GenerateOAuthURL 生成微信OAuth授权URL
func (u *IdentUser) GenerateOAuthURL(state string) string {
	if state == "" {
		// 生成随机state
		b := make([]byte, 16)
		rand.Read(b)
		state = base64.StdEncoding.EncodeToString(b)
	}

	return fmt.Sprintf("%s?appid=%s&redirect_uri=%s&response_type=code&scope=snsapi_userinfo&state=%s#wechat_redirect",
		oauthURL, u.config.AppID, url.QueryEscape(u.config.RedirectURI), state)
}

// GetAccessToken 通过授权码获取访问令牌
func (u *IdentUser) GetAccessToken(code string) (*TokenResponse, error) {
	url := fmt.Sprintf("%s?appid=%s&secret=%s&code=%s&grant_type=authorization_code",
		accessTokenURL, u.config.AppID, u.config.AppSecret, code)

	resp, err := u.client.R().Get(url)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("invalid status code: %d", resp.StatusCode())
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(resp.Body(), &tokenResp); err != nil {
		return nil, err
	}

	if tokenResp.ErrCode != 0 {
		return nil, fmt.Errorf("wechat error: %d - %s", tokenResp.ErrCode, tokenResp.ErrMsg)
	}

	return &tokenResp, nil
}

type BasicStableTokenRequest struct {
	AppID     string `json:"appid"`
	AppSecret string `json:"secret"`
	GrantType string `json:"grant_type"`
}

type BasicStableTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
}

// GetBasicStableToken 获取基础稳定令牌
func (u *IdentUser) GetBasicStableToken() (*BasicStableTokenResponse, error) {
	url := fmt.Sprintf("%s", basicStableTokenURL)

	req := &BasicStableTokenRequest{
		AppID:     u.config.AppID,
		AppSecret: u.config.AppSecret,
		GrantType: "client_credential",
	}

	resp, err := u.client.R().SetBody(req).Post(url)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("invalid status code: %d", resp.StatusCode())
	}

	var tokenResp BasicStableTokenResponse
	if err := json.Unmarshal(resp.Body(), &tokenResp); err != nil {
		return nil, err
	}

	if tokenResp.ErrCode != 0 {
		return nil, fmt.Errorf("wechat error: %d - %s", tokenResp.ErrCode, tokenResp.ErrMsg)
	}

	return &tokenResp, nil
}

type JSSdkTicketResponse struct {
	Ticket    string `json:"ticket"`
	ExpiresIn int    `json:"expires_in"`
	ErrCode   int    `json:"errcode"`
	ErrMsg    string `json:"errmsg"`
}

// JSSdkConfig JSSDK配置
type JSSdkConfig struct {
	AppID     string `json:"appId"`
	Timestamp int64  `json:"timestamp"`
	NonceStr  string `json:"nonceStr"`
	Signature string `json:"signature"`
}

// GetJSSdkTicket 获取JS-SDK票据
func (u *IdentUser) GetJSSdkTicket(token string) (*JSSdkTicketResponse, error) {
	url := fmt.Sprintf("%s?access_token=%s&type=jsapi",
		jssdkTicketURL, token)

	resp, err := u.client.SetRetryCount(3).GetClient().Get(url)
	if err != nil {
		return nil, err
	}

	defer func() {
		if err = resp.Body.Close(); err != nil {
			wslogger.Error(`feishu error:` + err.Error())
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("invalid status code: %d", resp.StatusCode)
	}

	var ticketResp JSSdkTicketResponse

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(body, &ticketResp); err != nil {
		return nil, err
	}

	if ticketResp.ErrCode != 0 {
		return nil, fmt.Errorf("wechat error: %d - %s", ticketResp.ErrCode, ticketResp.ErrMsg)
	}

	return &ticketResp, nil
}

// VerifyAccessToken 验证访问令牌
func (u *IdentUser) VerifyAccessToken(accessToken, openID string) error {
	url := fmt.Sprintf("https://api.weixin.qq.com/sns/auth?access_token=%s&openid=%s",
		accessToken, openID)

	resp, err := u.client.R().Get(url)
	if err != nil {
		return err
	}

	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}

	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return err
	}

	if result.ErrCode != 0 {
		return errors.New(result.ErrMsg)
	}

	return nil
}

// GetUserInfo 通过访问令牌获取用户信息
func (u *IdentUser) GetUserInfo(accessToken, openID string) (*UserProfile, error) {
	url := fmt.Sprintf("%s?access_token=%s&openid=%s&lang=zh_CN",
		userInfoURL, accessToken, openID)

	resp, err := u.client.SetRetryCount(3).GetClient().Get(url)
	if err != nil {
		return nil, err
	}

	defer func() {
		if err = resp.Body.Close(); err != nil {
			wslogger.Error(`feishu error:` + err.Error())
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("invalid status code: %d", resp.StatusCode)
	}

	var userResp struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
		UserProfile
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(body, &userResp); err != nil {
		return nil, err
	}

	if userResp.ErrCode != 0 {
		return nil, fmt.Errorf("wechat error: %d - %s", userResp.ErrCode, userResp.ErrMsg)
	}

	return &userResp.UserProfile, nil
}

// GenerateJSSdkConfig 生成JSSDK配置
// @Description: 根据ticket和url生成JSSDK签名配置
// @param ticket jsapi_ticket
// @param url 当前网页的URL，不包含#及其后面部分
// @return *JSSdkConfig JSSDK配置对象
// @return error 错误信息
func (u *IdentUser) GenerateJSSdkConfig(ticket, url string) (*JSSdkConfig, error) {
	// 生成随机字符串
	nonceStr := generateNonceStr()

	// 获取当前时间戳
	timestamp := time.Now().Unix()

	// 生成签名
	signature := generateSignature(ticket, nonceStr, timestamp, url)

	return &JSSdkConfig{
		AppID:     u.config.AppID,
		Timestamp: timestamp,
		NonceStr:  nonceStr,
		Signature: signature,
	}, nil
}

// generateNonceStr 生成随机字符串
func generateNonceStr() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// generateSignature 生成JSSDK签名
// 签名算法：
// 1. 对所有待签名参数按照字段名的ASCII码从小到大排序（字典序）
// 2. 使用URL键值对的格式（即key1=value1&key2=value2…）拼接成字符串string1
// 3. 对string1进行sha1签名，得到signature
func generateSignature(ticket, nonceStr string, timestamp int64, url string) string {
	// 构建待签名参数
	params := map[string]string{
		"jsapi_ticket": ticket,
		"noncestr":     nonceStr,
		"timestamp":    fmt.Sprintf("%d", timestamp),
		"url":          url,
	}

	// 获取所有key并排序
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// 拼接字符串
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", k, params[k]))
	}
	str := strings.Join(parts, "&")

	// SHA1签名
	h := sha1.New()
	h.Write([]byte(str))
	signature := hex.EncodeToString(h.Sum(nil))

	return signature
}
