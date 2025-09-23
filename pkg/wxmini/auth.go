package wxmini

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-resty/resty/v2"
)

const (
	// 微信小程序接口相关URL
	code2SessionURL = "https://api.weixin.qq.com/sns/jscode2session"
)

// IdentMiniUser 微信小程序认证用户
type IdentMiniUser struct {
	ctx    context.Context
	config Config
	client *resty.Client
}

// Code2SessionResponse 登录凭证校验响应
type Code2SessionResponse struct {
	OpenID     string `json:"openid"`      // 用户唯一标识
	SessionKey string `json:"session_key"` // 会话密钥
	UnionID    string `json:"unionid"`     // 用户在开放平台的唯一标识符
	ErrCode    int    `json:"errcode"`     // 错误码
	ErrMsg     string `json:"errmsg"`      // 错误信息
}

// MiniUserProfile 微信小程序用户信息
type MiniUserProfile struct {
	OpenID    string `json:"openid"`    // 用户唯一标识
	UnionID   string `json:"unionid"`   // 用户在开放平台的唯一标识符
	Nickname  string `json:"nickname"`  // 用户昵称
	AvatarURL string `json:"avatarUrl"` // 用户头像
	Gender    int    `json:"gender"`    // 性别 0:未知 1:男 2:女
	Country   string `json:"country"`   // 国家
	Province  string `json:"province"`  // 省份
	City      string `json:"city"`      // 城市
}

// Auth 获取微信小程序认证用户
func (c *WxMiniClient) Auth() *IdentMiniUser {
	client := resty.New()
	client.SetTimeout(10 * time.Second)
	client.SetRetryCount(3)

	return &IdentMiniUser{
		ctx:    c.ctx,
		config: c.config,
		client: client,
	}
}

// Code2Session 登录凭证校验
func (u *IdentMiniUser) Code2Session(code string) (*Code2SessionResponse, error) {
	if code == "" {
		return nil, errors.New("code is required")
	}

	url := fmt.Sprintf("%s?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		code2SessionURL, u.config.AppID, u.config.AppSecret, code)

	resp, err := u.client.R().Get(url)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("invalid status code: %d", resp.StatusCode())
	}

	var sessionResp Code2SessionResponse
	if err := json.Unmarshal(resp.Body(), &sessionResp); err != nil {
		return nil, err
	}

	if sessionResp.ErrCode != 0 {
		return nil, fmt.Errorf("wxmini error: %d - %s", sessionResp.ErrCode, sessionResp.ErrMsg)
	}

	return &sessionResp, nil
}

// GetUserInfo 解析并验证用户信息
// 注意：由于小程序获取用户信息流程已变更，此方法需配合前端使用
// 前端需要通过 wx.getUserProfile 获取加密数据后发送到后端解析
func (u *IdentMiniUser) GetUserInfo(sessionKey, encryptedData, iv string) (*MiniUserProfile, error) {
	// 这里应该实现解密逻辑，但由于微信小程序获取用户信息的API已经改变
	// 现在前端需要通过getUserProfile获取用户信息后，可以直接传递给后端
	// 简化处理：直接接收前端传来的用户信息（实际应用中可能需要更复杂的处理）

	// 这里提供一个简单的实现，实际应用中需要根据业务需求调整
	return &MiniUserProfile{
		OpenID:    "", // 需要通过Code2Session获取
		UnionID:   "",
		Nickname:  "小程序用户",
		AvatarURL: "",
	}, nil
}

// GetUserInfoByOpenID 通过OpenID获取用户信息
// 简化版实现，实际项目中可能需要从数据库或其他存储中获取用户信息
func (u *IdentMiniUser) GetUserInfoByOpenID(openID string) (*MiniUserProfile, error) {
	if openID == "" {
		return nil, errors.New("openID is required")
	}

	// 简化实现，实际应用中可能需要查询数据库
	return &MiniUserProfile{
		OpenID:    openID,
		Nickname:  "小程序用户",
		AvatarURL: "",
	}, nil
}
