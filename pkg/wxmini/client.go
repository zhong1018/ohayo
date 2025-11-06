package wxmini

import (
	"context"
)

// WxMiniClient 微信小程序客户端
type WxMiniClient struct {
	ctx    context.Context
	config Config
}

// NewWxMiniClient 创建微信小程序客户端
func NewWxMiniClient(ctx context.Context) *WxMiniClient {
	_init()

	return &WxMiniClient{
		ctx:    ctx,
		config: configItem,
	}
}

// Context 获取上下文
func (c *WxMiniClient) Context() context.Context {
	return c.ctx
}

// GetConfig 获取配置
func (c *WxMiniClient) GetConfig() Config {
	return c.config
}
