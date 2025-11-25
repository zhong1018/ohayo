package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	_const "ohayo/internal/common/consts"
	"ohayo/internal/common/global"
	"ohayo/pkg/utils"
	"ohayo/pkg/wslogger"

	"ohayo/internal/factory/payment"
	"ohayo/internal/model"
	request "ohayo/internal/request"
	requestMapp "ohayo/internal/request/mapp"
	responseCron "ohayo/internal/response/cron"
	responseMapp "ohayo/internal/response/mapp"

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
	}

	return db
}

// List 获取活动列表
func (s *ActivityService) List(param *ActivitySearchParam) ([]*model.Activity, error) {
	var results []*model.Activity
	db := s.getDbByFilter(param)
	err := db.Order("status asc, start_time desc").Find(&results).Error
	if err != nil {
		return nil, err
	}
	return results, nil
}

func (s *ActivityService) Detail(activityId int) (*model.Activity, error) {
	var activity model.Activity
	if err := s.db.Where("id = ?", activityId).First(&activity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("该活动已无法报名，去看看其他活动吧")
		}
		return nil, err
	}
	return &activity, nil
}

// GetOrCreateUserSign
func (s *ActivityService) GetOrCreateUserSign(userId, activityId int) (*model.UserSignUp, bool, error) {
	var userSignUp model.UserSignUp
	var isNew bool
	if err := s.db.Preload("User").Preload("UserProfile").Preload("Activity").Where(
		"user_id = ? AND activity_id = ?", userId, activityId).First(&userSignUp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 不存在，创建新记录
			userSignUp = model.UserSignUp{
				UserID:     userId,
				ActivityID: activityId,
				Status:     model.UserSignUpStatusUncompleted,
			}
			if err = s.db.Create(&userSignUp).Error; err != nil {
				return &userSignUp, isNew, err
			}
			if err = s.db.Preload("User").Preload("UserProfile").Preload("Activity").Where(
				"user_id = ? AND activity_id = ?", userId, activityId).First(&userSignUp).Error; err != nil {
				return &userSignUp, isNew, err
			}
			isNew = true
		} else {
			return &userSignUp, isNew, err
		}
	}

	return &userSignUp, isNew, nil
}

// SignUpActivity 报名活动
func (s *ActivityService) SignUpActivity(req requestMapp.SignUpActivityReq) (string, error) {
	userSignUp, _, err := s.GetOrCreateUserSign(req.UserId, req.ActivityId)
	if err != nil {
		return "", err
	}
	if userSignUp.User.IsSubmitProfile == _const.No {
		return "", errors.New("未填写个人信息，无法报名")
	}

	if utils.InArray(userSignUp.Status, []int{model.UserSignUpStatusCompleted, model.UserSignUpStatusCheckedIn, model.UserSignUpStatusAttended}) {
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
	userSignUp, isNew, err := s.GetOrCreateUserSign(req.UserId, req.ActivityId)
	if err != nil {
		return err
	}

	if userSignUp.User.IsSubmitProfile == _const.No {
		return errors.New("未填写个人信息，无法报名")
	}

	userProfile, err := NewUserProfileService(s.ctx, s.db).GetUserProfile(req.UserId)
	if err != nil {
		return err
	}
	if len(userProfile.RequiredFields()) > 0 {
		return errors.New("有必填的资料未填写")
	}

	if userSignUp.Activity == nil {
		return errors.New("该活动已无法报名，去看看其他活动吧")
	}

	switch userSignUp.UserProfile.Gender {
	case model.UserProfileGenderMale:
		if userSignUp.Activity.ManSignUpCount >= userSignUp.Activity.ManSignUpLimit {
			return errors.New("报名已结束期待下次参与")
		}
	case model.UserProfileGenderFemale:
		if userSignUp.Activity.WomanSignUpCount >= userSignUp.Activity.WomanSignUpLimit {
			return errors.New("报名已结束期待下次参与")
		}
	default:
		return errors.New("性别错误")
	}

	if userSignUp.Activity.Status != model.ActivityStatusOpen {
		return errors.New("活动截止报名或已结束 无法报名")
	}

	if !isNew {
		if userSignUp.Status == model.UserSignUpStatusUncompleted {
			return errors.New("活动已预报名")
		}
		if utils.InArray(userSignUp.Status, []int{model.UserSignUpStatusCompleted, model.UserSignUpStatusCheckedIn, model.UserSignUpStatusAttended}) {
			return errors.New("活动已报名")
		}
		userSignUp.Status = model.UserSignUpStatusUncompleted
		if err := s.db.Save(userSignUp).Error; err != nil {
			return err
		}
	}

	if userSignUp.User.IsFake == _const.Yes {
		return errors.New("虚拟用户无法报名")
	}

	return nil
}

// SignUpAfterPay 报名活动（线下付款后更新状态）
func (s *ActivityService) SignUpAfterPay(activityId int, userId int) error {
	userSignUp, _, err := s.GetOrCreateUserSign(userId, activityId)
	if err != nil {
		return err
	}
	if utils.InArray(userSignUp.Status, []int{model.UserSignUpStatusCompleted, model.UserSignUpStatusCheckedIn, model.UserSignUpStatusAttended}) {
		return errors.New("活动已报名")
	}
	if userSignUp.User.IsFake == _const.Yes {
		return errors.New("虚拟用户无法报名")
	}
	if userSignUp.UserProfile.Gender == model.UserProfileGenderMale {
		if userSignUp.Activity.ManSignUpCount+1 > userSignUp.Activity.ManSignUpLimit {
			return errors.New("此性别报名人数已达上限")
		}
	} else {
		if userSignUp.Activity.WomanSignUpCount+1 > userSignUp.Activity.WomanSignUpLimit {
			return errors.New("此性别报名人数已达上限")
		}
	}

	if userSignUp.Activity.ManSignUpCount+userSignUp.Activity.WomanSignUpCount+1 >= userSignUp.Activity.ManSignUpFakeCount+userSignUp.Activity.WomanSignUpCount {
		err = s.DeleteFakerUserSignUp(userSignUp.ActivityID, userSignUp.UserProfile.Gender)
		if err != nil {
			return err
		}
	}

	// 增加报名人数
	if err := s.AddSignUpNumWithGender(userSignUp.ActivityID, 1, userSignUp.UserProfile.Gender); err != nil {
		return err
	}
	// 更新报名状态
	return s.db.Model(&model.UserSignUp{}).Where("user_id = ? AND activity_id = ?", userId, activityId).Updates(map[string]interface{}{
		"status":         model.UserSignUpStatusCompleted,
		"completed_time": int(time.Now().Unix()),
	}).Error
}

// 删除活动一个虚拟账号报名根据性别来 优先同性别删除
func (s *ActivityService) DeleteFakerUserSignUp(activityId int, gender int) error {
	manUsers, womanUsers, err := s.GetGenderFakeUser()
	if err != nil {
		return err
	}
	if len(manUsers) == 0 && len(womanUsers) == 0 {
		return nil
	}
	userSignUp := &model.UserSignUp{}
	var deleteGender int
	if gender == model.UserProfileGenderMale {
		userSignUp, err = s.GetOneAvitvityFakeSignUpByGender(activityId, manUsers)
		if err != nil {
			return err
		}
		if userSignUp.ID > 0 {
			deleteGender = model.UserProfileGenderMale
		} else {
			userSignUp, err = s.GetOneAvitvityFakeSignUpByGender(activityId, womanUsers)
			if err != nil {
				return err
			}
			if userSignUp.ID > 0 {
				deleteGender = model.UserProfileGenderFemale
			}
		}
	} else {
		userSignUp, err = s.GetOneAvitvityFakeSignUpByGender(activityId, womanUsers)
		if err != nil {
			return err
		}
		if userSignUp.ID > 0 {
			deleteGender = model.UserProfileGenderFemale
		} else {
			userSignUp, err = s.GetOneAvitvityFakeSignUpByGender(activityId, manUsers)
			if err != nil {
				return err
			}
			if userSignUp.ID > 0 {
				deleteGender = model.UserProfileGenderMale
			}
		}
	}
	if userSignUp.ID > 0 {
		if err := s.DeleteUserSignUp(activityId, userSignUp.UserID, deleteGender); err != nil {
			return err
		}
	}
	return nil
}

// GetOneAvitvityFakeSignUpByGender 获取活动一个虚拟账号报名根据性别来
func (s *ActivityService) GetOneAvitvityFakeSignUpByGender(activityId int, userIds []int) (*model.UserSignUp, error) {
	var userSignUp model.UserSignUp
	if len(userIds) == 0 {
		return &userSignUp, nil
	}
	if err := s.db.Where("activity_id = ? AND user_id IN ?", activityId, userIds).First(&userSignUp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &userSignUp, nil
		}
		return nil, err
	}
	return &userSignUp, nil
}

// DeleteFakerUserSignUpByGender 删除活动一个虚拟账号报名根据性别来 优先同性别删除
func (s *ActivityService) DeleteFakerUserSignUpByGender(userIds []int) error {
	if err := s.db.Delete(&model.UserSignUp{}, "activity_id = ? AND user_id IN ?", userIds).Error; err != nil {
		return err
	}
	return nil
}

// FakerSignUpActivity 虚拟用户报名活动
func (s *ActivityService) FakerSignUpActivity(req requestMapp.FakerSignUpActivityReq) error {
	// 1. 随机查找faker用户 保证男生和女生人数比例对
	manCount := req.ManCount
	womanCount := req.WoManCount
	if manCount+womanCount == 0 {
		return errors.New("请输入报名人数")
	}
	manUsers, womanUsers, err := s.GetGenderFakeUser()
	if err != nil {
		return err
	}
	if len(womanUsers) < womanCount {
		return errors.New("女生虚拟用户不足")
	}
	if len(manUsers) < manCount {
		return errors.New("男生虚拟用户不足")
	}
	allUsers := append(manUsers, womanUsers...)
	err = s.ResetFakerUserSignUp(req.ActivityId, allUsers)
	if err != nil {
		return err
	}

	fakerUsers := append(manUsers[:manCount], womanUsers[:womanCount]...)

	for _, userId := range fakerUsers {
		if err := s.SignUpActivityFake(requestMapp.SignUpActivityReq{
			UserId:     userId,
			ActivityId: req.ActivityId,
		}); err != nil {
			return err
		}
	}

	return nil
}

// ResetFakerUserSignUp 重置虚拟用户报名状态
func (s *ActivityService) ResetFakerUserSignUp(activityId int, fakeUserIds []int) error {
	if err := s.db.Delete(&model.UserSignUp{}, "activity_id = ? AND user_id IN ?", activityId, fakeUserIds).Error; err != nil {
		return err
	}
	// 重置男女虚拟报名人数
	return s.db.Model(&model.Activity{}).Where("id = ?", activityId).Updates(map[string]interface{}{
		"man_sign_up_fake_count":   0,
		"woman_sign_up_fake_count": 0,
	}).Error
}

// 获取男生和女生的虚拟用户ID 并且打乱顺序
func (s *ActivityService) GetGenderFakeUser() ([]int, []int, error) {
	var users []*model.User
	if err := s.db.Model(&model.User{}).
		Where("is_fake = ?", _const.Yes).
		Find(&users).Error; err != nil {
		return []int{}, []int{}, err
	}
	var manUserIds []int
	var womanUserIds []int
	for _, user := range users {
		if user.Gender == model.UserProfileGenderMale {
			manUserIds = append(manUserIds, user.ID)
		} else {
			womanUserIds = append(womanUserIds, user.ID)
		}
	}
	// 打乱用户顺序
	utils.Shuffle(manUserIds)
	utils.Shuffle(womanUserIds)
	return manUserIds, womanUserIds, nil
}

// 虚拟用户报名（后台）
func (s *ActivityService) SignUpActivityFake(req requestMapp.SignUpActivityReq) error {
	userSignUp, isNew, err := s.GetOrCreateUserSign(req.UserId, req.ActivityId)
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

	if !isNew {
		return errors.New("活动已报名")
	}

	isUserFake := userSignUp.User.IsFake
	if isUserFake == _const.No {
		return errors.New("非虚拟用户无法报名")
	}

	if userSignUp.UserProfile.Gender == model.UserProfileGenderMale {
		if userSignUp.Activity.ManSignUpCount+userSignUp.Activity.ManSignUpFakeCount+1 > userSignUp.Activity.ManSignUpLimit {
			return errors.New("此性别报名人数已达上限")
		}
		if userSignUp.Activity.ManSignUpFakeCount+1 >= userSignUp.Activity.ManSignUpFakeLimit {
			return errors.New("此性别虚拟报名人数已达上限")
		}
	} else {
		if userSignUp.Activity.WomanSignUpCount+userSignUp.Activity.WomanSignUpFakeCount+1 > userSignUp.Activity.WomanSignUpLimit {
			return errors.New("此性别报名人数已达上限")
		}
		if userSignUp.Activity.WomanSignUpFakeCount+1 >= userSignUp.Activity.WomanSignUpFakeLimit {
			return errors.New("此性别虚拟报名人数已达上限")
		}
	}

	// 增加报名人数
	if err := s.AddSignUpFakeNumWithGender(userSignUp.ActivityID, 1, userSignUp.UserProfile.Gender); err != nil {
		return err
	}
	// 更新报名状态
	userSignUp.Status = model.UserSignUpStatusCompleted
	userSignUp.CompletedTime = int(time.Now().Unix())
	if err := s.db.Save(userSignUp).Error; err != nil {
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
		if userSignUp.UserProfile.Gender == model.UserProfileGenderMale {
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

// AddSignUpNumWithGender 活动报名人数+1（根据性别）
func (s *ActivityService) AddSignUpNumWithGender(activityId int, num int, gender int) error {
	var field string
	if gender == model.UserProfileGenderMale {
		field = "man_sign_up_count"
	} else {
		field = "woman_sign_up_count"
	}
	return s.db.Model(&model.Activity{}).Where("id = ?", activityId).Update(field, gorm.Expr(field+" + ?", num)).Error
}

// AddSignUpNumWithGender 活动虚拟报名人数+1（根据性别）
func (s *ActivityService) AddSignUpFakeNumWithGender(activityId int, num int, gender int) error {
	var field string
	if gender == model.UserProfileGenderMale {
		field = "man_sign_up_fake_count"
	} else {
		field = "woman_sign_up_fake_count"
	}
	return s.db.Model(&model.Activity{}).Where("id = ?", activityId).Update(field, gorm.Expr(field+" + ?", num)).Error
}

// DeleteUserSignUp 删除用户报名记录（虚拟报名）
func (s *ActivityService) DeleteUserSignUp(activityId int, userId int, gender int) error {
	// 删除虚拟报名记录
	if err := s.db.Delete(&model.UserSignUp{}, "activity_id = ? AND user_id = ?", activityId, userId).Error; err != nil {
		return err
	}
	// 减少虚拟报名人数
	if err := s.SubSignUpNumWithGender(activityId, 1, gender); err != nil {
		return err
	}

	return nil
}

// 减少虚拟报名人数（根据性别）
func (s *ActivityService) SubSignUpNumWithGender(activityId int, num int, gender int) error {
	var field string
	if gender == model.UserProfileGenderMale {
		field = "man_sign_up_fake_count"
	} else {
		field = "woman_sign_up_fake_count"
	}
	return s.db.Model(&model.Activity{}).Where("id = ?", activityId).Update(field, gorm.Expr(field+" - ?", num)).Error
}

func (s *ActivityService) AvtivitySignUpInfo(userId int) (*responseMapp.AvtivitySignUpInfoResp, error) {
	var resp responseMapp.AvtivitySignUpInfoResp
	if err := s.db.Model(&model.UserProfile{}).Where("user_id = ?", userId).Select("gender").First(&resp.Gender).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}

	var activityList []*model.Activity
	if err := s.db.Model(&model.Activity{}).Find(&activityList).Error; err != nil {
		return nil, err
	}

	// 获取用户报名状态
	signUpStatusMap := NewUserSignUpService(s.ctx, s.db).GetUserSignUpedStatusMap(userId)

	for _, activity := range activityList {
		signUpStatus := model.UserNoSignUped
		if status, ok := signUpStatusMap[activity.ID]; ok {
			signUpStatus = status
		}

		resp.List = append(resp.List, &responseMapp.AvtivitySignUpInfoItem{
			ID:               activity.ID,
			ManSignUpLimit:   activity.ManSignUpLimit,
			ManSignUpCount:   activity.ManSignTotalUpCount(),
			WomanSignUpLimit: activity.WomanSignUpLimit,
			WomanSignUpCount: activity.WomanSignTotalUpCount(),
			Status:           activity.Status,
			SignUpStatus:     signUpStatus,
		})
	}
	return &resp, nil
}

// ChangeActivitySignInEnd
func (s *ActivityService) ChangeActivitySignInEnd() (responseCron.ChangeActivitySignInEndResp, error) {
	var resp responseCron.ChangeActivitySignInEndResp
	// activity_sign_in_time
	endTime := time.Now().Unix() - int64(config.Int64("activity_sign_in_time"))
	var activityList []*model.Activity
	// 并且时间已经超过报名结束时间
	if err := s.db.Model(&model.Activity{}).Where("is_sign_in_end = ? AND start_time <= ?", _const.No, endTime).Find(&activityList).Error; err != nil {
		return resp, err
	}
	for _, activity := range activityList {
		resp.FilterActivityIds = append(resp.FilterActivityIds, activity.ID)
		// 使用事务
		err := s.db.WithContext(s.ctx).Transaction(func(tx *gorm.DB) error {
			ns := NewActivityService(s.ctx, tx)
			return ns.SetActivitySignInEnd(activity.ID)
		})
		if err != nil {
			resp.IsNotify = true
			resp.Results = append(resp.Results, responseCron.ChangeActivityResult{
				ActivityId: activity.ID,
				Success:    false,
				ErrorMsg:   err.Error(),
			})
		} else {
			resp.Results = append(resp.Results, responseCron.ChangeActivityResult{
				ActivityId: activity.ID,
				Success:    true,
			})
		}
	}
	return resp, nil
}

// 设置状态为签到结束 并且把所有虚拟用户的报名取消掉
func (s *ActivityService) SetActivitySignInEnd(activityId int) error {
	err := s.db.Model(&model.Activity{}).Where("id = ?", activityId).Update("is_sign_in_end", _const.Yes).Error
	if err != nil {
		return err
	}
	var fakerUserIds []int
	err = s.db.Model(&model.User{}).Where("is_fake = ?", _const.Yes).Pluck("id", &fakerUserIds).Error
	if err != nil {
		return err
	}
	if len(fakerUserIds) == 0 {
		return nil
	}
	// 删除所有虚拟用户的报名记录
	if err := s.db.Unscoped().Delete(&model.UserSignUp{}, "activity_id = ? AND user_id IN ?", activityId, fakerUserIds).Error; err != nil {
		return err
	}
	// 清零fake报名人数
	if err := s.db.Model(&model.Activity{}).Where("id = ?", activityId).Updates(map[string]interface{}{
		"man_sign_up_fake_count":   0,
		"woman_sign_up_fake_count": 0,
	}).Error; err != nil {
		return err
	}

	return nil
}

// GetActivityScanStatus
// @Description: 获取用户扫描活动二维码的状态
// @since 2024-11-17 18:00:00
func (s *ActivityService) GetActivityScanStatus(activityId int, userId int) (int, error) {
	key := fmt.Sprintf("%sscan:activity_id:%d:user_id:%d", global.RdsPrefix, activityId, userId)

	// 从 Redis 获取状态值
	result, err := global.Rds.Get(s.ctx, key).Result()
	if err != nil {
		// 如果 key 不存在，返回 0
		return 0, nil
	}

	// 将结果转换为 int
	status := 0
	if result != "" {
		statusInt, err := strconv.Atoi(result)
		if err != nil {
			return 0, err
		}

		status = statusInt
	}

	// 删除 Redis 中的 key
	if err := global.Rds.Del(s.ctx, key).Err(); err != nil {
		return 0, err
	}

	return status, nil
}
