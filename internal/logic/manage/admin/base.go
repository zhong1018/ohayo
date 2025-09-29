package admin

import (
	"ohayo/internal/logic"
	"gorm.io/gorm"

	"context"
)

type BaseLogic struct {
	logic.BaseLogic
	db  *gorm.DB
	ctx context.Context
}
