package common

import (
	"context"
	"fmt"
	"time"

	"ohayo/internal/common/global"
)

// UserSignUpCache
// @Description:
type UserSignUpCache struct {
	BaseCache
}

// NewUserSignUpCacheCache
// @Description:
// @return *UserSignUpCache
// @since 2022-11-24 16:22:07
func NewUserSignUpCacheCache(ctx context.Context) *UserSignUpCache {
	return &UserSignUpCache{BaseCache{ctx: ctx, rdb: global.Rds}}
}

func (ut *UserSignUpCache) getUserSignUpLockKey(activityId, userId int) string {
	return fmt.Sprintf(`%suser_sign_up:%d:%d`, global.RdsPrefix, activityId, userId)
}

func (ut *UserSignUpCache) setUserSignUpLockKey(activityId, userId int) bool {
	return ut.rdb.SetNX(ut.ctx, ut.getUserSignUpLockKey(activityId, userId), "1", time.Second*30).Val()
}

func (ut *UserSignUpCache) DelUserSignUpLock(activityId, userId int) {
	_ = ut.rdb.Del(ut.ctx, ut.getUserSignUpLockKey(activityId, userId)).Err()
}

func (ut *UserSignUpCache) GetUserSignUpLock(activityId, userId int) {
	// 强制等待拿到锁
	for {
		if lockRet := ut.setUserSignUpLockKey(activityId, userId); lockRet == true {
			break
		}

		// 等待一秒
		time.Sleep(time.Second)
	}
}
