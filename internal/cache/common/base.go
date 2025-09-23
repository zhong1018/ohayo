package common

import (
	"context"

	"github.com/go-redis/redis/v8"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2023/2/6 11:45

// BaseCache
// @Description:
type BaseCache struct {
	rdb *redis.Client
	ctx context.Context
}
