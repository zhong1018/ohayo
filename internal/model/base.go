/*
*
@Description:
@Author: MingQun Zhang
@Date: 2022/12/1
*
*/
package model

import (
	"strings"

	"ohayo/internal/request"

	"gorm.io/gorm"
)

// SetPage
// @Description:
// @since 2022-12-01 10:47:54
func SetPage(p request.PageReq) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if p.Page == nil {
			return db
		}
		var (
			total  int64 = 0
			offset       = 0
		)

		if p.Page.PageSize == 0 {
			p.Page.PageSize = 5
		}

		if p.Page.CurrentPage == 0 {
			p.Page.CurrentPage = 1
		}

		if !p.Page.NoNeedCount {
			tmpDB := db.Session(&gorm.Session{})
			tmpPreload := tmpDB.Statement.Preloads
			tmpDB.Statement.Preloads = map[string][]interface{}{}
			tmpDB.Statement.Selects = []string{}
			tmpDB.Count(&total)
			tmpDB.Statement.Preloads = tmpPreload
		}
		p.Init(p.Page.CurrentPage, p.Page.PageSize, int(total))
		offset = (p.Page.CurrentPage - 1) * p.Page.PageSize
		if p.Page.Offset > 0 {
			offset = p.Page.Offset
		}
		return db.Offset(offset).Limit(p.Page.PageSize)
	}
}

// EscapeLikeQuery
// @Description: 模糊搜索转义字符串
// @since 2024-06-21 11:13:47
func EscapeLikeQuery(keyword string) string {
	keyword = strings.ReplaceAll(keyword, `%`, `\%`)
	keyword = strings.ReplaceAll(keyword, `_`, `\_`)

	return keyword
}

// PageResult
type PageResult[T any] struct {
	List  T     `json:"list"`
	Total int64 `json:"total"`
}
