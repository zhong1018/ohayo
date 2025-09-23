package entity

import (
	"context"

	"gorm.io/gorm"

	"ohayo/internal/factory/handle_equity"
	request "ohayo/internal/request/manage"
	"ohayo/internal/service"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2024/5/10 21:00

type UserEntity struct {
	BaseEntity
}

func NewUserEntity(ctx context.Context, db *gorm.DB) *UserEntity {
	return &UserEntity{BaseEntity{ctx: ctx, db: db}}
}

// SystemGiftEquity
// @Description: 系统赠送权益
// @receiver ue
// @param args
// @return err
// @since 2024-07-17 20:39:47
func (ue *UserEntity) SystemGiftEquity(args request.GiftCoinsOrderRequest) (err error) {
	for _, userId := range args.UserIds {
		userInfo, err := service.NewUserService(ue.ctx, ue.db).GetUserById(userId)
		if err != nil {
			return err
		}

		item := request.GiftCoinsOrderRequestItem{
			UserId:     userId,
			GiftNum:    args.GiftNum,
			GiftReason: args.GiftReason,
			GiftType:   args.GiftType,
			AdminId:    args.AdminId,
			TimeNow:    args.TimeNow,
		}
		// 1.创建赠送记录
		giftRecord, err := service.NewUserAccountService(ue.ctx, ue.db).CreateSystemGiftRecord(item)
		if err != nil {
			return err
		}

		// 2.赠送权益
		equityFactory, err := handle_equity.NewEquityFactory(ue.ctx, ue.db, item.GiftType)
		if err != nil {
			return err
		}

		if err = equityFactory.SystemGift(giftRecord, *userInfo); err != nil {
			return err
		}

	}

	return nil
}
