package entity

import (
	"context"
	"gorm.io/gorm"
)

// @Title: 组合层
// @Author: MingQun Zhang
// @Date: 2023/6/29 17:16

type BaseEntity struct {
	db  *gorm.DB
	ctx context.Context
}
