package manage

import (
	"context"
	"github.com/go-redis/redis/v8"
)

// BaseCache
// @Description:
type BaseCache struct {
	rdb *redis.Client
	ctx context.Context
}
