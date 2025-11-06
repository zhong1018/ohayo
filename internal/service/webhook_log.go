package service

import (
	"context"

	"ohayo/internal/model"

	"gorm.io/gorm"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2023/6/19 14:25

type WebHookLogService struct {
	BaseService
}

func NewWebHookLogService(ctx context.Context, db *gorm.DB) *WebHookLogService {
	return &WebHookLogService{BaseService{ctx: ctx, db: db}}
}

// 写入调用日志
func (s *WebHookLogService) CreteWebHookLog(notificationUUID, transactionId, callbackParams, result string, callbackSource int) error {

	webHookLog := model.PaymentWebhookLog{
		NotificationUUID: notificationUUID,
		TransactionID:    transactionId,
		CallbackParams:   callbackParams,
		CallbackSource:   callbackSource,
		Result:           result,
	}
	err := s.db.Create(&webHookLog).Error

	return err
}
