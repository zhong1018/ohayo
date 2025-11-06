package service

import (
	"context"
	"gorm.io/gorm"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2022/12/30 17:26

// BaseService
// @Description:
type BaseService struct {
	db  *gorm.DB
	ctx context.Context
}
