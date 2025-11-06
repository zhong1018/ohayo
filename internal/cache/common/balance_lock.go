package common

import (
	"context"
	"fmt"
	"time"

	"ohayo/internal/common/global"
)

// BalanceLock
// @Description:
type BalanceLock struct {
	BaseCache
}

// NewUserBalanceLock
// @Description:
// @param rdb
// @return *CodeRisk
func NewBalanceLockCache(ctx context.Context) *BalanceLock {
	return &BalanceLock{BaseCache{rdb: global.Rds, ctx: ctx}}
}

func (l *BalanceLock) getLockKey(userId int) string {
	return fmt.Sprintf(`%saccount_balance_lock:%v`, global.RdsPrefix, userId)
}

func (l *BalanceLock) setLock(userId int) bool {
	return l.rdb.SetNX(l.ctx, l.getLockKey(userId), "1", time.Second*30).Val()
}

func (l *BalanceLock) DelLock(userId int) {
	_ = l.rdb.Del(l.ctx, l.getLockKey(userId)).Err()
}

func (l *BalanceLock) GetLock(userId int) {
	// 强制等待拿到锁
	for {
		if lockRet := l.setLock(userId); lockRet == true {
			break
		}

		// 等待一秒
		time.Sleep(time.Second)
	}
}
