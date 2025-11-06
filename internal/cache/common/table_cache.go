package common

import (
	"context"
	"fmt"

	"ohayo/internal/common/global"
)

type TableCache struct {
	tableName string
	BaseCache
}

func NewTableCache(tableName string) *TableCache {
	return &TableCache{tableName, BaseCache{rdb: global.Rds}}
}

func (c *TableCache) getTableCache(key string) string {
	return fmt.Sprintf(`%s%s:%v`, global.RdsPrefix, c.tableName, key)
}

func (c *TableCache) setTableCache(key string, value string) error {
	return c.rdb.Set(context.Background(), c.getTableCache(key), value, 60*10).Err()
}
func (c *TableCache) DelTableCache(key string) error {
	return c.rdb.Del(context.Background(), c.getTableCache(key)).Err()
}

func (c *TableCache) GetTableCache(key string) string {
	return c.getTableCache(key)
}

func (c *TableCache) SetTableCache(key string, value string) error {
	return c.setTableCache(key, value)
}
