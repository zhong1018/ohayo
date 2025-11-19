package mapp

import (
	"ohayo/internal/request"
)

type ListActivityResp struct {
	List []*ActivityItem `json:"list"`
	request.PageReq
}

type DetailActivityResp struct {
	Item *ActivityItem `json:"item"`
}

type SignUpActivityResp struct {
	PrepayID string `json:"prepay_id"` // 预订单id
}

type ActivityItem struct {
	ID               int                `json:"id"`                  // 主键ID
	Title            string             `json:"title"`               // 活动标题
	Desc             string             `json:"desc"`                // 活动描述
	Location         string             `json:"location"`            // 活动地点
	ManSignUpLimit   int                `json:"man_sign_up_limit"`   // 男生报名人数上限
	WomanSignUpLimit int                `json:"woman_sign_up_limit"` // 女生报名人数上限
	ManSignUpCount   int                `json:"man_sign_up_count"`   // 已报名男生人数
	WomanSignUpCount int                `json:"woman_sign_up_count"` // 已报名女生人数
	BannerImg        string             `json:"banner_img"`          // 活动背景图片
	Status           int                `json:"status"`              // 活动状态 1.进行中 2.截止报名 3.已结束
	SignUpStatus     int                `json:"sign_up_status"`      // 用户报名状态: 0=未报名, 1=待付款, 2=已报名(已付款), 3=已签到, 4=已参加, 5=已取消, 6=已过期
	ManPrice         float64            `json:"man_price"`           // 男生报名费用
	ManPriceJp       float64            `json:"man_price_jp"`        // 男生报名费用（日元）
	WomanPrice       float64            `json:"woman_price"`         // 女生报名费用
	WomanPriceJp     float64            `json:"woman_price_jp"`      // 女生报名费用（日元）
	IsSignInEnd      int                `json:"is_sign_in_end"`      // 是否签到结束 1.是 2.否
	Profiles         []*UserProfileItem `json:"profiles"`            // 报名的用户列表
	StartTime        int64              `json:"start_time"`          // 活动开始时间
	EndTime          int64              `json:"end_time"`            // 活动结束时间
}

type UserProfileItem struct {
	ID       int      `json:"id"`       // 主键ID
	UserID   int      `json:"user_id"`  // 用户ID
	Nickname string   `json:"nickname"` // 用户昵称
	Avatar   string   `json:"avatar"`   // 用户头像
	Gender   int      `json:"gender"`   // 用户性别 1.男 2.女
	Age      int      `json:"age"`      // 用户年龄
	Tags     []string `json:"tags"`     // 用户标签
}

type AvtivitySignUpInfoResp struct {
	Gender int                       `json:"gender"` // 用户性别 1.男 2.女
	List   []*AvtivitySignUpInfoItem `json:"list"`
}

type AvtivitySignUpInfoItem struct {
	ID               int `json:"id"`                  // 活动id
	ManSignUpLimit   int `json:"man_sign_up_limit"`   // 已报名男生上限
	ManSignUpCount   int `json:"man_sign_up_count"`   // 已报名男生人数
	WomanSignUpLimit int `json:"woman_sign_up_limit"` // 已报名女生上限
	WomanSignUpCount int `json:"woman_sign_up_count"` // 已报名女生人数
	Status           int `json:"status"`              // 活动状态 1.进行中 2.截止报名 3.已结束
	SignUpStatus     int `json:"sign_up_status"`      // 用户报名状态: 0=未报名, 1=待付款, 2=已报名(已付款), 3=已签到, 4=已参加, 5=已取消, 6=已过期
}

type MyActivityListResp struct {
	List []*MyActivityCard `json:"list"` // 活动列表
	request.PageReq
}

type MyActivityCard struct {
	ID           int    `json:"id"`             // 活动ID
	Title        string `json:"title"`          // 活动标题
	Location     string `json:"location"`       // 活动地点
	BannerImg    string `json:"banner_img"`     // 活动封面图
	StartTime    int64  `json:"start_time"`     // 活动开始时间
	EndTime      int64  `json:"end_time"`       // 活动结束时间
	SignUpStatus int    `json:"sign_up_status"` // 用户报名状态: 0=未报名, 1=待付款, 2=已报名(已付款), 3=已签到, 4=已参加, 5=已取消, 6=已过期
}

type ActivityScanNotifyResp struct {
	Status int `json:"status"` // 扫描状态: 0:未成功, 1:已成功
}
