package banner

import (
	"context"

	"gorm.io/gorm"

	"ohayo/internal/model"
	response "ohayo/internal/response/mapp"
	"ohayo/internal/service"
)

// @Title:
// @Author: yu lin zhong
// @Date: 2024/11/63 16:40

// BannerLogic
// @Description:
type BannerLogic struct {
	BaseLogic
}

// NewBannerLogic
// @Description:
// @param db
// @return *BannerLogic
// @since 2024-05-23 18:03:32
func NewBannerLogic(ctx context.Context, db *gorm.DB) *BannerLogic {
	return &BannerLogic{BaseLogic{ctx: ctx, db: db}}
}

func (l *BannerLogic) ListBanner() ([]*response.BannerListItem, error) {
	list, err := service.NewBannerService(l.ctx, l.db).List(&service.BannerSearchParam{
		Status: model.BannerStatusEnable,
	})
	if err != nil {
		l.AddError(err)
		return nil, err
	}

	var result = make([]*response.BannerListItem, 0)
	for _, banner := range list {
		result = append(result, &response.BannerListItem{
			ID:        banner.ID,
			BannerImg: banner.BannerImg,
		})
	}

	return result, nil
}

func (l *BannerLogic) DetailBanner(bannerId int) (*response.BannerItem, error) {
	banner, err := service.NewBannerService(l.ctx, l.db).GetById(bannerId)
	if err != nil {
		l.AddError(err)
		return nil, err
	}

	return &response.BannerItem{
		ID:        banner.ID,
		Title:     banner.Title,
		Desc:      banner.Desc,
		BannerImg: banner.BannerImg,
		Status:    banner.Status,
		JumpUri:   banner.JumpUri,
	}, nil
}
