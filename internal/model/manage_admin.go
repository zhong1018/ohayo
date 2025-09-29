package model

import (
	"gorm.io/plugin/soft_delete"
)

const (
	AdminStatusNormal = 1
	AdminStatusBan    = 2
)

const TableNameManageAdmin = "manage_admin"

// ManageAdmin mapped from table <manage_admin>
type ManageAdmin struct {
	ID            int                   `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`                                                   // 主键ID
	UserName      string                `gorm:"column:user_name;type:varchar(128);not null;uniqueIndex:uk_user_name,priority:1" json:"user_name"`             // 用户名
	NickName      string                `gorm:"column:nick_name;type:varchar(128);not null" json:"nick_name"`                                                 // 用户昵称
	IsSuperadmin  int                   `gorm:"column:is_superadmin;type:tinyint;not null;index:idx_is_superadmin,priority:1;default:2" json:"is_superadmin"` // 是否为超级管理员 1是 2否
	Password      string                `gorm:"column:password;type:varchar(64);not null" json:"password"`                                                    // 用户密码
	Salt          string                `gorm:"column:salt;type:varchar(10);not null" json:"salt"`                                                            // 密码盐
	LastLoginIP   string                `gorm:"column:last_login_ip;type:varchar(45);not null" json:"last_login_ip"`                                          // 最后登录IP
	LastLoginTime int                   `gorm:"column:last_login_time;type:int;not null" json:"last_login_time"`                                              // 最后登录时间
	Remark        string                `gorm:"column:remark;type:varchar(255);not null" json:"remark"`                                                       // 备注
	Status        int                   `gorm:"column:status;type:tinyint;not null;index:idx_status,priority:1;default:1" json:"status"`                      // 用户状态 1正常 2禁用
	CreateTime    int                   `gorm:"column:create_time;type:int(11);not null;default 0;autoCreateTime" json:"-"`                                   // 创建时间
	UpdateTime    int                   `gorm:"column:update_time;type:int(11);not null;default 0;autoUpdateTime" json:"-"`                                   // 更新时间
	DeleteTime    soft_delete.DeletedAt `gorm:"column:delete_time;type:int(11);not null;default 0;" json:"-"`                                                 // 删除时间
}

// TableName ManageAdmin's table name
func (*ManageAdmin) TableName() string {
	return TableNameManageAdmin
}
