package firebase

import (
	"context"
	"errors"
)

type FbClient struct {
	ctx  context.Context
	conf *Config
}

// NewClient
// @Description:
// @param ctx
// @param appPackageName
// @return *fbClient
// @since 2024-06-19 18:43:35
func NewClient(ctx context.Context, appPackageName string) (*FbClient, error) {
	_init()

	config, found := configMap[appPackageName]
	if !found {
		return nil, errors.New("FireBase配置不存在")
	}

	return &FbClient{
		ctx:  ctx,
		conf: &config,
	}, nil
}

func (f *FbClient) Context() context.Context {
	if f.ctx == nil {
		return context.Background()
	}

	return f.ctx
}

func (f *FbClient) GetConfig() *Config {
	return f.conf
}
