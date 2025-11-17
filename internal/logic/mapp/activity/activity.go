package activity

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"ohayo/internal/model"

	"gorm.io/gorm"

	requestBase "ohayo/internal/request"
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
	signUpStatusMap := service.NewUserSignUpService(l.ctx, l.db).GetUserSignUpedStatusMap(req.UserId)
	userProfile, err := service.NewUserProfileService(l.ctx, l.db).GetUserProfile(req.UserId)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		l.AddError(err)
		return nil, err
	}
	signUpUserProfileMap := service.NewUserSignUpService(l.ctx, l.db).GetUserSignUpedProfileMap(userProfile, list)
	var respList []*response.ActivityItem
	for _, item := range list {
		signUpStatus := model.UserNoSignUped
		if status, ok := signUpStatusMap[item.ID]; ok {
			signUpStatus = status
		}
		var profileItems []*response.UserProfileItem
		if _, ok := signUpUserProfileMap[item.ID]; ok {
			for _, profile := range signUpUserProfileMap[item.ID] {
				if profile == nil {
					continue
				}
				var images []string
				err = json.Unmarshal([]byte(profile.Images), &images)
				if err != nil {
					l.AddError(err)
					return nil, err
				}
				tags := make([]string, 0)
				for _, tag := range profile.ProfileTags {
					if tag.Type != model.ProfileTagTypeGuestShow {
						continue
					}
					tags = append(tags, tag.Title)
				}
				nickName := profile.Nickname
				if userProfile.ID == 0 || len(userProfile.RequiredFields()) > 0 {
					// 打码 例如 abc=>a** 或 张三=>张*
					runes := []rune(profile.Nickname)
					if len(runes) > 0 {
						nickName = string(runes[0]) + strings.Repeat("*", 2)
					}
				}
				profileItems = append(profileItems, &response.UserProfileItem{
					ID:       profile.ID,
					UserID:   profile.UserID,
					Nickname: nickName,
					Avatar:   images[0],
					Gender:   profile.Gender,
					Age:      profile.GetAge(),
					Tags:     tags,
				})
			}
		}
		respList = append(respList, &response.ActivityItem{
			ID:               item.ID,
			Title:            item.Title,
			Location:         item.Location,
			Desc:             item.Desc,
			Status:           item.Status,
			SignUpStatus:     signUpStatus,
			ManSignUpLimit:   item.ManSignUpLimit,
			WomanSignUpLimit: item.WomanSignUpLimit,
			ManSignUpCount:   item.ManSignTotalUpCount(),
			WomanSignUpCount: item.WomanSignTotalUpCount(),
			BannerImg:        item.BannerImg,
			ManPrice:         item.ManPrice,
			ManPriceJp:       item.ManPriceJp,
			WomanPrice:       item.WomanPrice,
			WomanPriceJp:     item.WomanPriceJp,
			IsSignInEnd:      item.IsSignInEnd,
			Profiles:         profileItems,
			StartTime:        item.StartTime,
			EndTime:          item.EndTime,
		})
	}
	return respList, nil
}

// DetailActivity
func (l *ActivityLogic) DetailActivity(userId, activityId int) (*response.ActivityItem, error) {
	item, err := service.NewActivityService(l.ctx, l.db).Detail(activityId)
	if err != nil {
		l.AddError(err)
		return nil, err
	}

	userSignUp, err := service.NewUserSignUpService(l.ctx, l.db).GetUserSignUp(userId, activityId)
	if err != nil {
		l.AddError(err)
		return nil, err
	}
	signUpStatus := model.UserNoSignUped
	if userSignUp != nil {
		signUpStatus = userSignUp.Status
	}
	userProfile, err := service.NewUserProfileService(l.ctx, l.db).GetUserProfile(userId)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		l.AddError(err)
		return nil, err
	}
	signUpUserProfileMap := service.NewUserSignUpService(l.ctx, l.db).GetUserSignUpedProfileMap(userProfile, []*model.Activity{item})
	var profileItems []*response.UserProfileItem
	if _, ok := signUpUserProfileMap[item.ID]; ok {
		for _, profile := range signUpUserProfileMap[item.ID] {
			if profile == nil {
				continue
			}
			var images []string
			err = json.Unmarshal([]byte(profile.Images), &images)
			if err != nil {
				l.AddError(err)
				return nil, err
			}
			tags := make([]string, 0)
			for _, tag := range profile.ProfileTags {
				if tag.Type != model.ProfileTagTypeGuestShow {
					continue
				}
				tags = append(tags, tag.Title)
			}
			nickName := profile.Nickname
			if userProfile.ID == 0 || len(userProfile.RequiredFields()) > 0 {
				// 打码 例如 abc=>a** 或 张三=>张*
				runes := []rune(profile.Nickname)
				if len(runes) > 0 {
					nickName = string(runes[0]) + strings.Repeat("*", 2)
				}
			}
			profileItems = append(profileItems, &response.UserProfileItem{
				ID:       profile.ID,
				UserID:   profile.UserID,
				Nickname: nickName,
				Avatar:   images[0],
				Gender:   profile.Gender,
				Age:      profile.GetAge(),
				Tags:     tags,
			})
		}
	}

	return &response.ActivityItem{
		ID:               item.ID,
		Title:            item.Title,
		Location:         item.Location,
		Desc:             item.Desc,
		Status:           item.Status,
		SignUpStatus:     signUpStatus,
		ManSignUpLimit:   item.ManSignUpLimit,
		WomanSignUpLimit: item.WomanSignUpLimit,
		ManSignUpCount:   item.ManSignTotalUpCount(),
		WomanSignUpCount: item.WomanSignTotalUpCount(),
		BannerImg:        item.BannerImg,
		ManPrice:         item.ManPrice,
		ManPriceJp:       item.ManPriceJp,
		WomanPrice:       item.WomanPrice,
		WomanPriceJp:     item.WomanPriceJp,
		IsSignInEnd:      item.IsSignInEnd,
		Profiles:         profileItems,
		StartTime:        item.StartTime,
		EndTime:          item.EndTime,
	}, nil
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

// SignUpActivityOffline
// @Description: 报名活动（线下付款）
// @since 2024-09-12 18:44:28
func (l *ActivityLogic) SignUpActivityOffline(req request.SignUpActivityReq) {
	sr := service.NewActivityService(l.ctx, l.db)
	err := sr.SignUpActivityOffline(req)
	if err != nil {
		l.AddError(err)
		return
	}
}

// FakerSignUpActivity
// @Description: 假报名活动
// @since 2024-09-12 18:44:28
func (l *ActivityLogic) FakerSignUpActivity(req request.FakerSignUpActivityReq) {
	sr := service.NewActivityService(l.ctx, l.db)
	err := sr.FakerSignUpActivity(req)
	if err != nil {
		l.AddError(err)
		return
	}
}

// AvtivitySignUpInfo
// @Description: 轮循-活动报名信息(报名人数)
// @since 2024-09-12 18:44:28
func (l *ActivityLogic) AvtivitySignUpInfo(userId int) (*response.AvtivitySignUpInfoResp, error) {
	sr := service.NewActivityService(l.ctx, l.db)
	resp, err := sr.AvtivitySignUpInfo(userId)
	if err != nil {
		l.AddError(err)
		return nil, err
	}
	return resp, nil
}

// MyActivityList
// @Description: 我的活动列表
// @since 2024-11-17 18:00:00
func (l *ActivityLogic) MyActivityList(userId int, req *request.MyActivityListReq) (*response.MyActivityListResp, error) {
	// 设置默认分页参数
	pageSize := req.Page.PageSize
	if pageSize == 0 {
		pageSize = 10 // 默认每页10条
	}
	currentPage := req.Page.CurrentPage
	if currentPage == 0 {
		currentPage = 1 // 默认第一页
	}

	// 从数据库分页查询用户报名的活动
	userSignUps, total, err := service.NewUserSignUpService(l.ctx, l.db).GetUserSignUpActivitiesWithPage(
		userId,
		req.TabType,
		currentPage,
		pageSize,
	)
	if err != nil {
		l.AddError(err)
		return nil, err
	}

	// 构建活动卡片列表
	var cards = make([]*response.MyActivityCard, 0)
	for _, userSignUp := range userSignUps {
		if userSignUp.Activity == nil {
			continue
		}

		activity := userSignUp.Activity
		signUpStatus := l.mapSignUpStatus(userSignUp.Status)

		card := &response.MyActivityCard{
			ID:           activity.ID,
			Title:        activity.Title,
			Location:     activity.Location,
			BannerImg:    activity.BannerImg,
			StartTime:    activity.StartTime,
			EndTime:      activity.EndTime,
			SignUpStatus: signUpStatus,
		}

		cards = append(cards, card)
	}

	// 构造响应
	resp := &response.MyActivityListResp{
		List: cards,
		PageReq: requestBase.PageReq{
			Page: &requestBase.PageFieldReq{},
		},
	}
	resp.Init(currentPage, pageSize, int(total))

	return resp, nil
}

// mapSignUpStatus 将数据库的报名状态映射到前端的状态
// 数据库: 0=未报名, 1=待付款, 2=已完成(已付款), 3=已取消
// 前端: 1=待付款, 2=已报名待参加, 3=已签到, 4=已参加
func (l *ActivityLogic) mapSignUpStatus(dbStatus int) int {
	switch dbStatus {
	case model.UserSignUpStatusUncompleted: // 1 - 未完成（等待支付完成）
		return 1 // 待付款
	case model.UserSignUpStatusCompleted: // 2 - 已完成
		return 2 // 已报名待参加 (默认状态，实际签到和参加需要后续字段支持)
	default:
		return 2
	}
}

// GetActivityScanStatus
// @Description: 获取用户扫描活动二维码的状态
// @since 2024-11-17 18:00:00
func (l *ActivityLogic) GetActivityScanStatus(activityId int, userId int) (int, error) {
	sr := service.NewActivityService(l.ctx, l.db)
	status, err := sr.GetActivityScanStatus(activityId, userId)
	if err != nil {
		l.AddError(err)
		return 0, err
	}
	return status, nil
}
