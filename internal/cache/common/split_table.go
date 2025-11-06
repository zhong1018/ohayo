package common

import (
	"context"
	"fmt"
	"time"

	"ohayo/internal/common/global"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2024/6/18 下午3:41

// SplitTable
// @Description:
type SplitTable struct {
	BaseCache
}

// NewUserSplitTable
// @Description:
// @param rdb
// @return *CodeRisk
func NewSplitTableCache(ctx context.Context) *SplitTable {
	return &SplitTable{BaseCache{rdb: global.Rds, ctx: ctx}}
}

func (st *SplitTable) getSplitTableKey(keyPrefix string, splitId int) string {
	return fmt.Sprintf(`%ssplit_table:%s:%d`, global.RdsPrefix, keyPrefix, splitId)
}

func (st *SplitTable) GetSplitTableName(keyPrefix string, splitType int, splitId int) string {
	return st.rdb.HGet(context.Background(), st.getSplitTableKey(keyPrefix, splitId), fmt.Sprintf("%d", splitType)).Val()
}

func (st *SplitTable) SetSplitTableName(keyPrefix string, splitType int, splitId int, splitTableName string) {
	redisKey := st.getSplitTableKey(keyPrefix, splitId)
	st.rdb.HSet(context.Background(), redisKey, splitType, splitTableName)
	st.rdb.Expire(context.Background(), redisKey, time.Hour*360) // 15天过期
}

func (st *SplitTable) DelSplitTableName(keyPrefix string, splitId int) {
	st.rdb.Del(context.Background(), st.getSplitTableKey(keyPrefix, splitId))
}
