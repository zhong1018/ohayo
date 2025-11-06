package manage

import (
	"context"
	"fmt"
	"time"

	"ohayo/internal/common/global"
)

// AdminToken
// @Description:
type AdminToken struct {
	BaseCache
}

// NewAdminToken
// @Description:
// @return *HomeToken
// @since 2022-11-24 16:22:07
func NewAdminToken(ctx context.Context) *AdminToken {
	return &AdminToken{BaseCache{rdb: global.Rds, ctx: ctx}}
}

func (at *AdminToken) getAdminTokenKey(id int) string {
	return fmt.Sprintf(`%sadmin_token:%d`, global.RdsPrefix, id)
}

// SetToken
// @Description:
// @receiver ht
// @param id
// @param token
// @return error
// @since 2022-11-24 16:26:40
func (at *AdminToken) SetToken(id int, token string) error {

	return at.rdb.Set(at.ctx, at.getAdminTokenKey(id), token, time.Hour*24*14).Err()
}

// DeleteToken
// @Description:
// @receiver ht
// @param id
// @return error
// @since 2022-11-30 11:56:47
func (at *AdminToken) DeleteToken(id int) error {
	return at.rdb.Del(at.ctx, at.getAdminTokenKey(id)).Err()
}

// GetToken
// @Description:
// @receiver ht
// @param id
// @return map[string]string
// @since 2022-11-24 16:28:34
func (at *AdminToken) GetToken(id int) string {

	token, err := at.rdb.Get(at.ctx, at.getAdminTokenKey(id)).Result()
	if err != nil {
		return token
	}

	return token
}
