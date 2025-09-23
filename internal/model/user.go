package model

import "gorm.io/plugin/soft_delete"

const (
	UserStatusNormal     = 1
	UserStatusBan        = 2
	UserStatusDeactivate = 3

	UserTypeGuest    = 1 // 访客用户
	UserTypeRegister = 2 // 注册用户

	ClientOsAndroid = "android"
	ClientOsIOS     = "ios"
	ClientOsMac     = "macos"
	ClientOsWindows = "windows"
	ClientOsWeb     = "web"

	// 用户来源
	UserSourceTypeOrganic   = 1 // 自然流量
	UserSourceTypeMarketing = 2 // 营销投放
)

const TableNameUser = "user"

// User mapped from table <user>
type User struct {
	ID              int                   `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`                      // 主键ID
	ClientType      int                   `gorm:"column:client_type;type:tinyint;not null" json:"client_type"`                     // 客户端类型 1iOS 2Android 3Web
	Name            string                `gorm:"column:name;type:varchar(255);not null" json:"name"`                              // 用户姓名
	Avatar          string                `gorm:"column:avatar;type:varchar(500);not null" json:"avatar"`                          // 头像地址
	Gender          int                   `gorm:"column:gender;type:tinyint;not null" json:"gender"`                               // 性别 0其他 1男 2女
	UserType        int                   `gorm:"column:user_type;type:tinyint;not null" json:"user_type"`                         // 用户类型 0未知类型 1游客用户 2注册用户
	Status          int                   `gorm:"column:status;type:tinyint;not null" json:"status"`                               // 状态 0未知状态 1正常 2禁用 3注销
	Udid            string                `gorm:"column:udid;type:varchar(255);not null" json:"udid"`                              // 设备唯一标识
	CountryID       int                   `gorm:"column:country_id;type:int;not null" json:"country_id"`                           // 国家ID
	RegisterIP      string                `gorm:"column:register_ip;type:varchar(45);not null" json:"register_ip"`                 // 注册IP
	RegisterTime    int                   `gorm:"column:register_time;type:int;not null" json:"register_time"`                     // 注册时间
	RegisterType    int                   `gorm:"column:register_type;type:tinyint;not null" json:"register_type"`                 // 注册类型 0游客 1Line 2Apple 3Google
	LastLoginIP     string                `gorm:"column:last_login_ip;type:varchar(45);not null" json:"last_login_ip"`             // 最后登录IP
	LastLoginTime   int                   `gorm:"column:last_login_time;type:int;not null" json:"last_login_time"`                 // 最后登录时间
	LastLoginType   int                   `gorm:"column:last_login_type;type:tinyint;not null" json:"last_login_type"`             // 最后登录类型 0游客 1Line 2Apple 3Google
	DeactivateTime  int                   `gorm:"column:deactivate_time;type:int;not null" json:"deactivate_time"`                 // 停用时间
	SourceType      int                   `gorm:"column:source_type;type:tinyint;not null" json:"source_type"`                     // 来源类型 0未知 1自然流量 2营销流量
	SourceChannel   string                `gorm:"column:source_channel;type:varchar(255);not null" json:"source_channel"`          // 来源渠道
	RechargeBlocked int                   `gorm:"column:recharge_blocked;type:tinyint;not null;default:2" json:"recharge_blocked"` // 是否禁用充值 1是 2否
	AdjustAdid      string                `gorm:"column:adjust_adid;type:varchar(32);not null" json:"adjust_adid"`                 // Adjust设备标识符
	UserAgent       string                `gorm:"column:user_agent;type:varchar(255);not null" json:"user_agent"`                  // UserAgent(上报Adjust使用)
	CreateTime      int                   `gorm:"column:create_time;type:int(11);not null;default 0;autoCreateTime" json:"-"`      // 创建时间
	UpdateTime      int                   `gorm:"column:update_time;type:int(11);not null;default 0;autoUpdateTime" json:"-"`      // 更新时间
	DeleteTime      soft_delete.DeletedAt `gorm:"column:delete_time;type:int(11);not null;default 0;" json:"-"`                    // 删除时间
}

// TableName User's table name
func (*User) TableName() string {
	return TableNameUser
}
