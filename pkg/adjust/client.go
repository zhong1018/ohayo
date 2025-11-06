package adjust

import (
	"context"
)

type AdjustClient struct {
	ctx  context.Context
	conf *Config
}

// NewClient
// @Description: 初始化客户端
// @param ctx
// @param appPackageName
// @return *AdjustClient
// @since 2025-05-20 15:16:44
func NewClient(ctx context.Context, appPackageName string) *AdjustClient {
	_init()

	config, found := configMap[appPackageName]
	if !found {
		return nil
	}

	return &AdjustClient{
		ctx:  ctx,
		conf: &config,
	}
}

func (f *AdjustClient) Context() context.Context {
	if f.ctx == nil {
		return context.Background()
	}

	return f.ctx
}

func (f *AdjustClient) GetConfig() *Config {
	return f.conf
}
