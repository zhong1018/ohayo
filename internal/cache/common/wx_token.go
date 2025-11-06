package common

import (
	"context"
	"errors"
	"fmt"
	"ohayo/internal/common/global"
	"ohayo/pkg/wechat"
	"time"

	"github.com/go-redis/redis/v8"
)

// WxTokenCache
// @Description: 微信令牌缓存
type WxTokenCache struct {
	cli *wechat.IdentUser
	BaseCache
}

// NewWxTokenCache
// @Description:
// @param rdb
// @return *WxTokenCache
func NewWxTokenCache(ctx context.Context) *WxTokenCache {
	wxClient := wechat.NewWxClient(ctx)
	wxIdent := wxClient.Auth()
	return &WxTokenCache{cli: wxIdent, BaseCache: BaseCache{ctx: ctx, rdb: global.Rds}}
}

func (c *WxTokenCache) getWxTokenKey() string {
	return fmt.Sprintf(`%s%s`, global.RdsPrefix, "wx:basic_stable_token")
}

// GetBasicStableToken 获取基础稳定令牌缓存
func (c *WxTokenCache) GetBasicStableToken() (string, error) {
	// 从缓存中获取基础稳定令牌
	token, err := c.rdb.Get(c.ctx, c.getWxTokenKey()).Result()
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			return "", err
		}
	}
	// 如果缓存中没有基础稳定令牌，调用接口并设置缓存
	if token == "" {
		// 调用接口获取基础稳定令牌
		tokenResp, err := c.cli.GetBasicStableToken()
		if err != nil {
			return "", err
		}
		// 提前20s过期
		err = c.SetBasicStableToken(tokenResp.AccessToken, tokenResp.ExpiresIn-20)
		if err != nil {
			return "", err
		}
		token = tokenResp.AccessToken
	}

	return token, nil
}

// SetBasicStableToken 设置基础稳定令牌缓存
func (c *WxTokenCache) SetBasicStableToken(token string, expiresIn int) error {
	err := c.rdb.Set(c.ctx, c.getWxTokenKey(), token, time.Duration(expiresIn)*time.Second).Err()
	if err != nil {
		return err
	}
	return nil
}

// GetJSSdkTicket 获取JS-SDK票据
func (c *WxTokenCache) GetJSSdkTicket() (string, error) {
	token, err := c.GetBasicStableToken()
	if err != nil {
		return "", err
	}
	signResp, err := c.cli.GetJSSdkTicket(token)
	if err != nil {
		return "", err
	}
	return signResp.Ticket, nil
}
