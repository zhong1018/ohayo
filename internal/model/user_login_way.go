package model

import (
	"gorm.io/plugin/soft_delete"
)

const (
	LoginTypeWxMiniApp = 1 // 小程序
	LoginTypeWxWeb     = 2 // 微信服务号
	LoginTypeApple     = 3 // apple
	LoginTypeGoogle    = 4 // google
	LoginTypeLine      = 5 // line
	LoginTypeEmail     = 6 // email
)

const TableNameUserLoginWay = "user_login_way"

// UserLoginWay mapped from table <user_login_way>
type UserLoginWay struct {
	ID         int                   `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`                                     // 主键ID
	UserID     int                   `gorm:"column:user_id;type:int;not null;index:idx_user_id,priority:1" json:"user_id"`                   // 用户ID
	LoginType  int                   `gorm:"column:login_type;type:tinyint;not null" json:"login_type"`                                      // 登录类型 0游客 1Line 2Apple 3Google
	LoginName  string                `gorm:"column:login_name;type:varchar(255);not null;index:idx_login_name,priority:1" json:"login_name"` // 登录名
	Password   string                `gorm:"column:password;type:varchar(32);not null" json:"password"`                                      // 密码
	Salt       string                `gorm:"column:salt;type:varchar(6);not null" json:"salt"`                                               // 盐值
	ThirdUID   string                `gorm:"column:third_uid;type:varchar(255);not null;index:idx_third_uid,priority:1" json:"third_uid"`    // 联合登录第三方UID
	CreateTime int                   `gorm:"column:create_time;type:int(11);not null;default 0;autoCreateTime" json:"-"`                     // 创建时间
	UpdateTime int                   `gorm:"column:update_time;type:int(11);not null;default 0;autoUpdateTime" json:"-"`                     // 更新时间
	DeleteTime soft_delete.DeletedAt `gorm:"column:delete_time;type:int(11);not null;default 0;" json:"-"`                                   // 删除时间
	User       User                  `form:"-" gorm:"foreignKey:UserID;references:ID" json:"-"`
}

// TableName UserLoginWay's table name
func (*UserLoginWay) TableName() string {
	return TableNameUserLoginWay
}
