package wechat

import (
	"context"
)

// WxClient 微信客户端
type WxClient struct {
	ctx    context.Context
	config Config
}

// NewWxClient 创建微信客户端
func NewWxClient(ctx context.Context) *WxClient {
	_init()

	return &WxClient{
		ctx:    ctx,
		config: configItem,
	}
}

// Context 获取上下文
func (c *WxClient) Context() context.Context {
	return c.ctx
}

// GetConfig 获取配置
func (c *WxClient) GetConfig() Config {
	return c.config
}
