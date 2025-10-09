package service

import (
	"context"
	"errors"
	"fmt"
	_const "ohayo/internal/common/consts"
	"ohayo/pkg/utils"
	"ohayo/pkg/wslogger"
	"time"

	"ohayo/internal/factory/payment"
	"ohayo/internal/model"
	request "ohayo/internal/request"
	requestMapp "ohayo/internal/request/mapp"

	"github.com/google/uuid"
	"github.com/gookit/config/v2"
	"gorm.io/gorm"
)

// ActivityService 活动服务
type ActivityService struct {
	BaseService
}

// NewActivityService 创建新的活动服务实例
func NewActivityService(ctx context.Context, db *gorm.DB) *ActivityService {
	return &ActivityService{BaseService: BaseService{db: db, ctx: ctx}}
}

type ActivitySearchParam struct {
	ID     uint
	Fields []string
	Limit  int
	// 分页支持
	PageReq *request.PageReq
	SortReq *request.SortReq
}

// getDbByFilter 根据查询条件构建db
func (s *ActivityService) getDbByFilter(param *ActivitySearchParam) *gorm.DB {
	db := s.db.Model(&model.Activity{})

	if param.PageReq != nil {
		db = db.Scopes(model.SetPage(*param.PageReq))
	}

	if param.ID > 0 {
		db = db.Where("id = ?", param.ID)
	}

	if len(param.Fields) > 0 {
		db = db.Select(param.Fields)
	}

	if param.Limit > 0 {
		db = db.Limit(param.Limit)
	}

	if param.SortReq != nil && param.SortReq.Sort.Field != "" {
		db = db.Order(fmt.Sprintf("%s %s", param.SortReq.Sort.Field, param.SortReq.Sort.Type))
	} else {
		// 默认排序
		db = db.Order("start_time desc")
	}

	return db
}

// List 获取活动列表
func (s *ActivityService) List(param *ActivitySearchParam) ([]*model.Activity, error) {
	var results []*model.Activity
	db := s.getDbByFilter(param)
	err := db.Find(&results).Error
	if err != nil {
		return nil, err
	}
	return results, nil
}

func (s *ActivityService) Detail(activityId int) (*model.Activity, error) {
	var activity model.Activity
	if err := s.db.Where("id = ?", activityId).First(&activity).Error; err != nil {
		return nil, err
	}
	return &activity, nil
}

// GetOrCreateUserSign
func (s *ActivityService) GetOrCreateUserSign(userId, activityId int) (*model.UserSignUp, error) {
	var userSignUp model.UserSignUp
	if err := s.db.Preload("User").Preload("Activity").Where(
		"user_id = ? AND activity_id = ?", userId, activityId).First(&userSignUp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 不存在，创建新记录
			userSignUp = model.UserSignUp{
				UserID:     userId,
				ActivityID: activityId,
				Status:     model.UserSignUpStatusUncompleted,
			}
			if err = s.db.Create(&userSignUp).Error; err != nil {
				return &userSignUp, err
			}
			if err = s.db.Preload("User").Preload("Activity").Where(
				"user_id = ? AND activity_id = ?", userId, activityId).First(&userSignUp).Error; err != nil {
				return &userSignUp, err
			}
		} else {
			return &userSignUp, err
		}
	}

	return &userSignUp, nil
}

// SignUpActivity 报名活动
func (s *ActivityService) SignUpActivity(req requestMapp.SignUpActivityReq) (string, error) {
	userSignUp, err := s.GetOrCreateUserSign(req.UserId, req.ActivityId)
	if err != nil {
		return "", err
	}
	if userSignUp.User.IsSubmitProfile == _const.No {
		return "", errors.New("未填写个人信息，无法报名")
	}

	if userSignUp.Status == model.UserSignUpStatusCompleted {
		return "", errors.New("活动已报名")
	}

	if userSignUp.Activity == nil {
		return "", errors.New("活动不存在")
	}

	if userSignUp.Activity.Status != model.ActivityStatusOpen {
		return "", errors.New("活动截止报名或已结束 无法报名")
	}

	return s.GetPrepayID(userSignUp)
}

// SignUpActivityOffline 报名活动（线下付款）
func (s *ActivityService) SignUpActivityOffline(req requestMapp.SignUpActivityReq) error {
	userSignUp, err := s.GetOrCreateUserSign(req.UserId, req.ActivityId)
	if err != nil {
		return err
	}

	if userSignUp.User.IsSubmitProfile == _const.No {
		return errors.New("未填写个人信息，无法报名")
	}

	if userSignUp.Activity == nil {
		return errors.New("活动不存在")
	}

	if userSignUp.Activity.Status != model.ActivityStatusOpen {
		return errors.New("活动截止报名或已结束 无法报名")
	}
	// 增加报名人数
	if err := s.AddSignUpNum(userSignUp.ActivityID, 1); err != nil {
		return err
	}

	return nil
}

// 获取预订单ID
func (s *ActivityService) GetPrepayID(userSignUp *model.UserSignUp) (string, error) {
	timeNow := int(time.Now().Unix())
	expireTime := userSignUp.CreateTime + int(config.Int64("wechat.pay_expire_time"))
	if userSignUp.PrepayID == "" || expireTime < timeNow {
		orderSn := utils.Md5(uuid.New().String())
		// 不存在或过期，创建新记录
		wxPayCli, err := payment.NewPayFactory(model.OrderPayTypeWechat)
		if err != nil {
			return "", err
		}
		var price float64
		if userSignUp.User.Gender == model.UserProfileGenderMale {
			price = userSignUp.Activity.ManPrice
		} else {
			price = userSignUp.Activity.WomanPrice
		}
		prepayID, err := wxPayCli.CreateJsapiOrder(s.ctx, &payment.WechatOrderInfo{
			OpenID:      userSignUp.User.Udid,
			OutTradeNo:  orderSn,
			Amount:      int(price) * 100,
			Description: config.String("activity_product_title", "活动报名费"),
			TimeExpire:  timeNow + int(config.Int64("wechat.pay_expire_time")),
		})
		if err != nil {
			return "", err
		}
		wslogger.Custom("get_prepay_id", fmt.Sprintf("sign_up_id=%d,user_id=%d, activity_id=%d, prepay_id=%s, order_sn=%s, price=%f",
			userSignUp.ID, userSignUp.UserID, userSignUp.ActivityID, prepayID, orderSn, price))
		userSignUp.PrepayID = prepayID
		userSignUp.OrderSn = orderSn
		userSignUp.PrepayPrice = float64(price)
		userSignUp.PrepayCreateTime = timeNow
		if err = s.db.Save(userSignUp).Error; err != nil {
			return "", err
		}
	}

	return userSignUp.PrepayID, nil
}

// AddSignUpNum 活动报名人数+1
func (s *ActivityService) AddSignUpNum(activityId int, num int) error {
	return s.db.Model(&model.Activity{}).Where("id = ?", activityId).Update("sign_up_count", gorm.Expr("sign_up_count + ?", num)).Error
}
