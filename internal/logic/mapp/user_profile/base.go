package user_profile

import (
	"context"

	"gorm.io/gorm"

	"ohayo/internal/logic"
)

type BaseLogic struct {
	logic.BaseLogic
	db  *gorm.DB
	ctx context.Context
}
