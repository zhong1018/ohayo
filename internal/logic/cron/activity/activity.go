package activity

import (
	"context"
	"encoding/json"

	"ohayo/internal/logic/cron"
	"ohayo/pkg/feishu_msg"

	"gorm.io/gorm"

	responseCron "ohayo/internal/response/cron"
	"ohayo/internal/service"
)

// @Title:
// @UserProfileor: MingQun Zhang
// @Date: 2024/5/23 17:23

// UserProfileLogic
// @Description:
type ActivityLogic struct {
	BaseLogic
}

// NewUserProfileLogic
// @Description:
// @param db
// @return *ActivityLogic
// @since 2024-05-23 18:03:32
func NewActivityLogic(ctx context.Context, db *gorm.DB) *ActivityLogic {
	return &ActivityLogic{BaseLogic{ctx: ctx, db: db}}
}

// ChangeActivitySignInEnd
// @Description: 变更活动报名结束时间
// @since 2024-06-20 15:46:55
func (l *ActivityLogic) ChangeActivitySignInEnd() responseCron.ChangeActivitySignInEndResp {
	var resp responseCron.ChangeActivitySignInEndResp
	var err error
	err = cron.RunWithAutoLock("ChangeActivitySignInEnd", func() error {
		sr := service.NewActivityService(l.ctx, l.db)
		resp, err = sr.ChangeActivitySignInEnd()
		if err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		l.AddError(err)
		return resp
	}

	if resp.IsNotify {
		msg, _ := json.Marshal(resp)
		feishu_msg.SendMsgSync(string(msg))
	}

	return resp
}
