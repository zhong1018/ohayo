package line

import (
	"context"
	"errors"
)

type LineClient struct {
	ctx  context.Context
	conf *Config
}

// NewLineClient
// @Description:
// @param config
// @param logger
// @return *LineClient
// @since 2025-04-15 17:29:22
func NewLineClient(ctx context.Context, appPackageName string) (*LineClient, error) {
	_init()

	config, found := configMap[appPackageName]
	if !found {
		return nil, errors.New("Line配置不存在")
	}

	return &LineClient{
		ctx:  ctx,
		conf: &config,
	}, nil
}

func (l *LineClient) Context() context.Context {
	if l.ctx == nil {
		return context.Background()
	}

	return l.ctx
}

func (l *LineClient) GetConfig() *Config {
	return l.conf
}
