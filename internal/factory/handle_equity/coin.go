package handle_equity

import (
	"errors"

	"ohayo/internal/factory/payment"
	"ohayo/internal/model"
	"ohayo/internal/service"
)

// @Title: 购买代币
// @Author: MingQun Zhang
// @Date: 2024/5/6 10:53

type Coin struct {
	BaseStruct
}

func (c *Coin) OrderSuccess(orderInfo *model.PaymentOrder, paymentInfo payment.PaymentInfo) (bool, error) {
	// 查询购买的产品信息
	productService := service.NewProductService(c.ctx, c.db)
	productInfo, err := productService.GetProductById(orderInfo.ProductID)
	if err != nil {
		return false, err
	}

	userAccountService := service.NewUserAccountService(c.ctx, c.db)
	err = userAccountService.AccountBalanceAdd(orderInfo.UserID, float64(productInfo.RewardCoinNum), model.AccountOperateTypeOrderRecharge, orderInfo.ID)
	if err != nil {
		return false, err
	}

	return true, nil
}

func (c *Coin) OrderRefund(orderInfo *model.PaymentOrder) error {
	// 查询购买的产品信息
	productService := service.NewProductService(c.ctx, c.db)
	productInfo, err := productService.GetProductById(orderInfo.ProductID)
	if err != nil {
		return err
	}

	userAccountService := service.NewUserAccountService(c.ctx, c.db)
	err = userAccountService.AccountBalanceSub(orderInfo.UserID, float64(productInfo.RewardCoinNum), model.AccountOperateTypeOrderRefund, orderInfo.ID)
	if err != nil {
		return err
	}

	return nil
}

// SystemGift
// @Description: 系统赠送 后台
// @receiver c
// @param giftRecord
// @param userInfo
// @return error
// @since 2025-06-19 11:35:54
func (c *Coin) SystemGift(giftRecord *model.SystemGiftRecord, userInfo model.User) error {
	if giftRecord.GiftData.Coins == nil {
		return nil
	}

	coins := *giftRecord.GiftData.Coins

	if coins < 1 {
		return errors.New("赠送钻石数量必须大于0")
	}

	userAccountService := service.NewUserAccountService(c.ctx, c.db)
	err := userAccountService.AccountBalanceAdd(userInfo.ID, float64(coins), model.AccountOperateTypeActivityGift, giftRecord.ID)
	if err != nil {
		return err
	}

	return nil
}
