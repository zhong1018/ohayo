package manage

import (
	"ohayo/internal/common/global"

	"context"
	"fmt"
	"time"
)

// Auth
// @Description:
type Auth struct {
	BaseCache
}

// NewAuth
// @Description:
// @param rdb
// @return *Power
func NewAuth(ctx context.Context) *Auth {
	return &Auth{BaseCache{rdb: global.Rds, ctx: ctx}}
}

func (a *Auth) getAdminAuthKey(adminId int) string {
	return fmt.Sprintf(`%sadmin_auth:%d`, global.RdsPrefix, adminId)
}

func (a *Auth) getLogAuthKey() string {
	return fmt.Sprintf(`%sadmin_log_auth`, global.RdsPrefix)
}

// AdminAuthCacheIsExist
// @Description: 判断权限缓存是否存在
// @receiver a
// @param adminId
// @return int64
// @since 2024-11-08 09:50:07
func (a *Auth) AdminAuthCacheIsExist(adminId int) bool {
	return a.rdb.Exists(a.ctx, a.getAdminAuthKey(adminId)).Val() == 1
}

// AdminAuthIsValidator
// @Description: 判断路由是否存在集合中
// @receiver a
// @param adminId
// @param routePath
// @return bool
// @since 2024-11-08 09:54:24
func (a *Auth) AdminAuthIsValidator(adminId int, routePath string) bool {
	return a.rdb.SIsMember(a.ctx, a.getAdminAuthKey(adminId), routePath).Val()
}

// SetAdminAuthCache
// @Description: 添加权限缓存
// @receiver a
// @param adminId
// @param authList
// @return error
// @since 2024-11-08 10:00:45
func (a *Auth) SetAdminAuthCache(adminId int, authList []string) error {

	interfaceSlice := make([]interface{}, len(authList))
	for _, v := range authList {
		interfaceSlice = append(interfaceSlice, v)
	}
	err := a.rdb.SAdd(a.ctx, a.getAdminAuthKey(adminId), interfaceSlice...).Err()
	if err != nil {
		return err
	}

	return a.rdb.Expire(a.ctx, a.getAdminAuthKey(adminId), time.Hour*24*14).Err()
}

// DelAdminAuthCache
// @Description: 删除权限缓存
// @receiver a
// @param adminId
// @return error
// @since 2024-11-08 10:04:29
func (a *Auth) DelAdminAuthCache(adminId int) error {
	return a.rdb.Del(a.ctx, a.getAdminAuthKey(adminId)).Err()
}

// LogAuthCacheIsExist
// @Description: 判断日志权限缓存是否存在
// @receiver a
// @return int64
// @since 2024-11-08 09:50:07
func (a *Auth) LogAuthCacheIsExist() bool {
	return a.rdb.Exists(a.ctx, a.getLogAuthKey()).Val() == 1
}

// LogAuthIsValidator
// @Description: 判断路由是否存在集合中
// @receiver a
// @param routePath
// @return bool
// @since 2024-11-08 09:54:24
func (a *Auth) LogAuthIsValidator(routePath string) bool {
	return a.rdb.SIsMember(a.ctx, a.getLogAuthKey(), routePath).Val()
}

// SetLogAuthCache
// @Description: 添加日志权限缓存
// @receiver a
// @param authList
// @return error
// @since 2024-11-08 10:00:45
func (a *Auth) SetLogAuthCache(authList []string) error {

	interfaceSlice := make([]interface{}, len(authList))
	for _, v := range authList {
		interfaceSlice = append(interfaceSlice, v)
	}
	err := a.rdb.SAdd(a.ctx, a.getLogAuthKey(), interfaceSlice...).Err()
	if err != nil {
		return err
	}

	return a.rdb.Expire(a.ctx, a.getLogAuthKey(), time.Hour*24*14).Err()
}

// DelLogAuthCache
// @Description: 删除日志权限缓存
// @receiver a
// @return error
// @since 2024-11-08 10:04:29
func (a *Auth) DelLogAuthCache() error {
	return a.rdb.Del(a.ctx, a.getLogAuthKey()).Err()
}
