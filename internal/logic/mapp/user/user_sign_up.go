package user

import (
	"context"

	"gorm.io/gorm"

	"ohayo/internal/service"
)

// @Title:
// @UserSignUpor: MingQun Zhang
// @Date: 2024/5/23 17:23

// UserSignUpLogic
// @Description:
type UserSignUpLogic struct {
	BaseLogic
}

// NewUserSignUpLogic
// @Description:
// @param db
// @return *UserSignUpLogic
// @since 2024-05-23 18:03:32
func NewUserSignUpLogic(ctx context.Context, db *gorm.DB) *UserSignUpLogic {
	return &UserSignUpLogic{BaseLogic{ctx: ctx, db: db}}
}

// SubmitUserSignUp
// @Description: 提交个人信息
// @since 2024-09-12 18:44:28
func (l *UserSignUpLogic) GetUserSignUpedActivityIds(userId int) []int {
	return service.NewUserSignUpService(l.ctx, l.db).GetUserSignUpedActivityIds(userId)
}
