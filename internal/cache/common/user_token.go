package common

import (
	"context"
	"fmt"
	"time"

	"ohayo/internal/common/global"
)

// UserToken
// @Description:
type UserToken struct {
	BaseCache
}

const UserTokenTypeMiniApp = "wx_mapp"
const UserTokenTypeApp = "app"
const UserTokenTypeWxWeb = "wx_web"

// NewUserTokenCache
// @Description:
// @return *UserToken
// @since 2022-11-24 16:22:07
func NewUserTokenCache(ctx context.Context) *UserToken {
	return &UserToken{BaseCache{ctx: ctx, rdb: global.Rds}}
}

func (ut *UserToken) getUserTokenKey(userId int, tokenType string) string {
	return fmt.Sprintf(`%suser_token:%s:%d`, global.RdsPrefix, tokenType, userId)
}

// SetToken
// @Description:
// @receiver ht
// @param id
// @param token
// @return error
// @since 2022-11-24 16:26:40
func (ut *UserToken) SetToken(userId int, tokenType string, token string) error {

	return ut.rdb.Set(ut.ctx, ut.getUserTokenKey(userId, tokenType), token, time.Hour*24*14).Err()
}

// RefreshTokenTTL
// @Description:
// @receiver ut
// @param id
// @param tokenType
// @return error
// @since 2024-07-30 19:01:49
func (ut *UserToken) RefreshTokenTTL(userId int, tokenType string) error {

	return ut.rdb.Expire(ut.ctx, ut.getUserTokenKey(userId, tokenType), time.Hour*24*14).Err()
}

// DeleteToken
// @Description:
// @receiver ht
// @param id
// @return error
// @since 2022-11-30 11:56:47
func (ut *UserToken) DeleteToken(userId int, tokenType string) error {

	return ut.rdb.Del(ut.ctx, ut.getUserTokenKey(userId, tokenType)).Err()
}

// GetToken
// @Description:
// @receiver ht
// @param id
// @return map[string]string
// @since 2022-11-24 16:28:34
func (ut *UserToken) GetToken(userId int, tokenType string) string {

	return ut.rdb.Get(ut.ctx, ut.getUserTokenKey(userId, tokenType)).Val()
}

func (ut *UserToken) getUserLoginLockKey(udid string) string {
	return fmt.Sprintf(`%suser_login_lock:%s`, global.RdsPrefix, udid)
}

func (ut *UserToken) setUserLoginLock(udid string) bool {
	return ut.rdb.SetNX(ut.ctx, ut.getUserLoginLockKey(udid), "1", time.Second*30).Val()
}

func (ut *UserToken) DelUserLoginLock(udid string) {
	_ = ut.rdb.Del(ut.ctx, ut.getUserLoginLockKey(udid)).Err()
}

func (ut *UserToken) GetUserLoginLock(udid string) {
	// 强制等待拿到锁
	for {
		if lockRet := ut.setUserLoginLock(udid); lockRet == true {
			break
		}

		// 等待一秒
		time.Sleep(time.Second)
	}
}
