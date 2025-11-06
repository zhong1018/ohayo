package request

/**
@Description:
@Author: MingQun Zhang
@Date: 2022/11/22
**/

import (
	"errors"
	"io"

	"ohayo/pkg/validate"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// WithError
// @Description:
type WithError struct {
	validate.Errors
}

func init() {
	validate.Config(func(opt *validate.GlobalOption) {
		opt.StopOnError = false
	})
}

// ShouldBindJson
// @Description:
// @return error
func ShouldBindJson(c *gin.Context, obj interface{}) error {
	err := c.ShouldBindBodyWith(obj, binding.JSON)
	if err != nil && err != io.EOF {
		if gin.Mode() == gin.ReleaseMode {
			return errors.New(`参数格式错误`)
		}

		return err
	}

	if v := validate.Struct(obj); v.Validate() == false {
		return v.Errors
	}

	return nil
}
func ShouldBindQuery(c *gin.Context, obj interface{}) error {
	err := c.ShouldBindQuery(obj)
	if err != nil && err != io.EOF {
		if gin.Mode() == gin.ReleaseMode {
			return errors.New(`参数格式错误`)
		}

		return err
	}

	if v := validate.Struct(obj); v.Validate() == false {
		return v.Errors
	}

	return nil
}

// ShouldBindForm
// @Description:
func ShouldBindForm(c *gin.Context, obj interface{}) error {
	err := c.ShouldBind(obj)
	if err != nil {
		if gin.Mode() == gin.ReleaseMode {
			return errors.New(`参数格式错误`)
		}

		return err
	}

	if v := validate.Struct(obj); v.Validate() == false {
		return v.Errors
	}

	return nil
}

// SortReq
// @Description:
// @since 2024-05-19 14:44:21
type SortReq struct {
	Sort Sort `json:"sort"`
}

type Sort struct {
	Field string `json:"field"`
	Type  string `json:"type" validate:"required_with:Sort.Field|enum:asc,desc"`
}

// PageReq
// @Description: 分页base
// @since 2022-12-01 10:33:07
type PageReq struct {
	Page *PageFieldReq `json:"page" validate:"required" message:"required:分页信息不能为空"`
}

// PageFieldReq
// @Description: 分页字段
// @since 2022-12-29 18:56:16
type PageFieldReq struct {
	CurrentPage int `json:"current_page" validate:"required|int" message:"required:当前页不能为空"`
	PageSize    int `json:"page_size" validate:"int|max:200" message:"max:每页条数最大为200"`
	Total       int `json:"total"`
	PageCount   int `json:"page_count"`

	NoNeedCount bool `json:"-"` // 是否不需要统计
	Offset      int  `json:"-"` // 自定义offset
}

type DeleteStatus int

const (
	DeleteStatusAll      DeleteStatus = iota
	DeleteStatusDelete                // 已软删除
	DeleteStatusNoDelete              // 未删除
)

// Init
// @Description:
// @since 2022-12-01 10:56:14
func (p *PageReq) Init(currentPage int, pageSize int, total int) {
	if currentPage == 0 {
		pageSize = 0
	} else if pageSize == 0 {
		pageSize = 10
	}

	p.Page.CurrentPage = currentPage
	p.Page.PageSize = pageSize
	p.Page.Total = total

	pageCount := 1
	if p.Page.Total == 0 {
		pageCount = 0
	}
	if p.Page.CurrentPage != 0 && p.Page.PageSize != 0 {
		pageCount = p.Page.Total / p.Page.PageSize
		if p.Page.Total%p.Page.PageSize > 0 {
			pageCount++
		}
	}
	p.Page.PageCount = pageCount
}
