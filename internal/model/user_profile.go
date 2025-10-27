package model

import (
	"time"

	"gorm.io/plugin/soft_delete"
)

const TableNameUserProfile = "user_profile"

const (
	UserProfileGenderMale   = 1 // 男
	UserProfileGenderFemale = 2 // 女
)

type LocationIds []int // 位置ID列表 国家-省份-城市

// UserProfile mapped from table <user_profile>
type UserProfile struct {
	ID             int    `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`                    // 主键ID
	UserID         int    `gorm:"column:user_id;type:int;not null;index:idx_user_id,priority:1" json:"user_id"`  // 用户ID
	Nickname       string `gorm:"column:nickname;type:varchar(255);not null;default ''" json:"nickname"`         // 昵称
	Birth          int    `gorm:"column:birth;type:int;not null;default 0" json:"birth"`                         // 生日时间戳
	Height         int    `gorm:"column:height;type:smallint;not null;default 0" json:"height"`                  // 身高
	BodyType       int    `gorm:"column:body_type;type:tinyint;not null;default 0" json:"body_type"`             // 体型 1.纤瘦、2.标准、3.微胖、4.健硕
	EducationLevel int    `gorm:"column:education_level;type:tinyint;not null;default 0" json:"education_level"` // 学历 大学本科 2.硕士 3.博士 4.其他
	Gender         int    `gorm:"column:gender;type:tinyint;not null;default 0" json:"gender"`                   // 性别 1.男 2.女
	FindGender     int    `gorm:"column:find_gender;type:tinyint;not null;default 0" json:"find_gender"`         // 寻找的性别 1.男 2.女
	School         string `gorm:"column:school;type:varchar(255);not null;default ''" json:"school"`             // 学校
	JobId          int    `gorm:"column:job_id;type:int;not null;default 0" json:"job_id"`                       // 职业配置id
	JobName        string `gorm:"column:job_name;type:varchar(255);not null;default ''" json:"job_name"`         // 职业名称
	IncomeType     int    `gorm:"column:income_type;type:tinyint;not null;default 0" json:"income_type"`         // 收入类型 1.1000元以下 2.1000-2000元 3.2000-3000元 4.3000-5000元 5.5000元以上
	Email          string `gorm:"column:email;type:varchar(255);not null;default ''" json:"email"`               // 邮箱
	// Remark          string                `gorm:"column:remark;type:varchar(511);not null;default ''" json:"remark"`                     // 补充说明
	Intro           string                `gorm:"column:intro;type:varchar(511);not null;default ''" json:"intro"`                       // 个人介绍
	OperationRemark string                `gorm:"column:operation_remark;type:varchar(511);not null;default ''" json:"operation_remark"` // 运营备注
	Images          string                `gorm:"column:images;type:varchar(511);not null;default ''" json:"images"`                     // 个人图片列表
	CurentLocation  LocationIds           `gorm:"column:location;type:varchar(255);not null;default ''" json:"location"`                 // 位置
	IsFake          int                   `gorm:"column:is_fake;type:tinyint;not null;default 2" json:"is_fake"`                         // 是否为假用户 1.是 2.否
	CreateTime      int                   `gorm:"column:create_time;type:int;not null;default 0;autoCreateTime" json:"create_time"`      // 创建时间
	UpdateTime      int                   `gorm:"column:update_time;type:int;not null;default 0;autoUpdateTime" json:"update_time"`      // 更新时间
	DeleteTime      soft_delete.DeletedAt `gorm:"column:delete_time;type:int;not null;default 0;" json:"-"`                              // 删除时间
	ProfileTags     []*ProfileTag         `gorm:"many2many:user_profile_tags;joinForeignKey:ProfileID;joinReferences:TagID" json:"tags"`
}

// GetAge 获取用户年龄
func (u *UserProfile) GetAge() int {
	if u.Birth == 0 {
		return 0
	}
	return time.Now().Year() - time.Unix(int64(u.Birth), 0).Year()
}

// TableName UserLoginWay's table name
func (*UserProfile) TableName() string {
	return TableNameUserProfile
}
