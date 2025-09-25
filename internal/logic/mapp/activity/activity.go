package activity

import (
	"context"

	"gorm.io/gorm"

	request "ohayo/internal/request/mapp"
	response "ohayo/internal/response/mapp"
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

func (l *ActivityLogic) ListActivity(req *request.ListActivityReq) ([]*response.ActivityItem, error) {
	list, err := service.NewActivityService(l.ctx, l.db).List(&service.ActivitySearchParam{
		PageReq: &req.PageReq,
	})
	if err != nil {
		l.AddError(err)
		return nil, err
	}

	var respList []*response.ActivityItem
	for _, item := range list {
		respList = append(respList, &response.ActivityItem{
			ID:           item.ID,
			Title:        item.Title,
			Location:     item.Location,
			Desc:         item.Desc,
			Status:       item.Status,
			SignUpLimit:  item.SignUpLimit,
			SignUpCount:  item.SignUpCount,
			BannerImg:    item.BannerImg,
			ManPrice:     item.ManPrice,
			ManPriceJp:   item.ManPriceJp,
			WomanPrice:   item.WomanPrice,
			WomanPriceJp: item.WomanPriceJp,
			StartTime:    item.StartTime,
			EndTime:      item.EndTime,
		})
	}
	return respList, nil
}

// SignUpActivity
// @Description: 报名活动
// @since 2024-09-12 18:44:28
func (l *ActivityLogic) SignUpActivity(req request.SignUpActivityReq) string {
	// 暂时支付功能还没接
	sr := service.NewActivityService(l.ctx, l.db)
	prepayID, err := sr.SignUpActivity(req)
	if err != nil {
		l.AddError(err)
		return ""
	}

	return prepayID
}
