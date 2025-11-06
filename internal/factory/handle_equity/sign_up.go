package handle_equity

import (
	"ohayo/internal/model"
	"ohayo/internal/service"
)

// @Title: 购买代币
// @Author: MingQun Zhang
// @Date: 2024/5/6 10:53

type SignUp struct {
	BaseStruct
}

func (c *SignUp) OrderSuccess(orderInfo *model.PaymentOrder) (bool, error) {
	// 设置报名完成
	err := service.NewUserSignUpService(c.ctx, c.db).UpdateSignUpStatus(orderInfo.UserID, orderInfo.ActivityID, model.UserSignUpStatusCompleted)
	if err != nil {
		return false, err
	}
	user, err := service.NewUserService(c.ctx, c.db).GetUserById(orderInfo.UserID)
	if err != nil {
		return false, err
	}
	// 活动报名人数+1
	err = service.NewActivityService(c.ctx, c.db).AddSignUpNumWithGender(orderInfo.ActivityID, 1, user.Gender)
	if err != nil {
		return false, err
	}

	return true, nil
}
