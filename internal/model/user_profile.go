package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"ohayo/pkg/utils"
	"time"

	"gorm.io/plugin/soft_delete"
)

const TableNameUserProfile = "user_profile"

const (
	UserProfileGenderMale   = 1 // 男
	UserProfileGenderFemale = 2 // 女
)

type Itemds []int // 位置ID列表

// UserProfile mapped from table <user_profile>
type UserProfile struct {
	ID                    int                   `gorm:"column:id;type:int;primaryKey;autoIncrement:true" json:"id"`                                  // 主键ID
	UserID                int                   `gorm:"column:user_id;type:int;not null;index:idx_user_id,priority:1" json:"user_id"`                // 用户ID
	Nickname              string                `gorm:"column:nickname;type:varchar(255);not null;default ''" json:"nickname"`                       // 昵称
	Birth                 int                   `gorm:"column:birth;type:int;not null;default 0" json:"birth"`                                       // 生日时间戳
	Height                int                   `gorm:"column:height;type:smallint;not null;default 0" json:"height"`                                // 身高
	EducationLevel        int                   `gorm:"column:education_level;type:tinyint;not null;default 0" json:"education_level"`               // 学历 1.大学本科 2.硕士 3.博士 4.其他 5.大专
	Gender                int                   `gorm:"column:gender;type:tinyint;not null;default 0" json:"gender"`                                 // 性别 1.男 2.女
	School                string                `gorm:"column:school;type:varchar(255);not null;default ''" json:"school"`                           // 学校
	JobId                 int                   `gorm:"column:job_id;type:int;not null;default 0" json:"job_id"`                                     // 职业配置id
	JobName               string                `gorm:"column:job_name;type:varchar(255);not null;default ''" json:"job_name"`                       // 职业名称
	IncomeType            int                   `gorm:"column:income_type;type:tinyint;not null;default 0" json:"income_type"`                       // 收入类型 1.1000元以下 2.1000-2000元 3.2000-3000元 4.3000-5000元 5.5000元以上
	IncomeDisplay         int                   `gorm:"column:income_display;type:tinyint;not null;default 1" json:"income_display"`                 // 是否展示收入 1.展示 2.不展示
	Email                 string                `gorm:"column:email;type:varchar(255);not null;default ''" json:"email"`                             // 邮箱
	Intro                 string                `gorm:"column:intro;type:varchar(511);not null;default ''" json:"intro"`                             // 个人介绍
	OperationRemark       string                `gorm:"column:operation_remark;type:varchar(511);not null;default ''" json:"operation_remark"`       // 运营备注
	Images                string                `gorm:"column:images;type:varchar(511);not null;default ''" json:"images"`                           // 个人图片列表
	BodyType              int                   `gorm:"column:body_type;type:tinyint;not null;default 0" json:"body_type"`                           // 体型 1.纤瘦、2.标准、3.微胖、4.健硕
	LocationCityId        int                   `gorm:"column:location_city_id;type:int;not null;default 0" json:"location_city_id"`                 // 当前居住位置(日本城市)
	HomeLocationCountryId int                   `gorm:"column:home_location_country_id;type:int;not null;default 0" json:"home_location_country_id"` // 家乡位置(国家)
	HomeLocationStateId   int                   `gorm:"column:home_location_state_id;type:int;not null;default 0" json:"home_location_state_id"`     // 家乡位置(省份)
	HomeLocationCityId    int                   `gorm:"column:home_location_city_id;type:int;not null;default 0" json:"home_location_city_id"`       // 家乡位置(城市)
	PersonalityType       int                   `gorm:"column:personality_type;type:tinyint;not null;default 0" json:"personality_type"`             // 人格类型 1.INTJ 2.INTP 3.ENTJ 4.ENTP 5.INFJ 6.INFP 7.ENFJ 8.ENFP 9.ISTJ 10.ISFJ 11.ESTJ 12.ESFJ 13.ISTP 14.ISFP 15.ESTP 16.ESFP
	LifeIntro             string                `gorm:"column:life_intro;type:varchar(511);not null;default ''" json:"life_intro"`                   // 生活近况与家庭背景
	HobbyIntro            string                `gorm:"column:hobby_intro;type:varchar(511);not null;default ''" json:"hobby_intro"`                 // 性格与兴趣爱好
	LifeStyleIntro        string                `gorm:"column:life_style_intro;type:varchar(511);not null;default ''" json:"life_style_intro"`       // 生活方式与习惯
	FindGender            int                   `gorm:"column:find_gender;type:tinyint;not null;default 0" json:"find_gender"`                       // 寻找的性别 1.男 2.女
	FindLocationCityIds   Itemds                `gorm:"column:find_location_city_ids;type:json;not null" json:"find_location_city_ids"`              // 希望对方地址(日本城市列表)
	FindAgeMin            int                   `gorm:"column:find_age_min;type:int;not null;default 0" json:"find_age_min"`                         // 寻找的年龄下限
	FindAgeMax            int                   `gorm:"column:find_age_max;type:int;not null;default 0" json:"find_age_max"`                         // 寻找的年龄上限
	FindHeightMin         int                   `gorm:"column:find_height_min;type:int;not null;default 0" json:"find_height_min"`                   // 寻找的身高下限
	FindHeightMax         int                   `gorm:"column:find_height_max;type:int;not null;default 0" json:"find_height_max"`                   // 寻找的身高上限
	FindBodyTypes         Itemds                `gorm:"column:find_body_types;type:json;not null" json:"find_body_types"`                            // 寻找的体型列表
	FindEducationLevels   Itemds                `gorm:"column:find_education_levels;type:json;not null" json:"find_education_levels"`                // 寻找的学历列表 1.大学本科 2.硕士 3.博士 5.专科
	FindOtherIntro        string                `gorm:"column:find_other_intro;type:varchar(511);not null;default ''" json:"find_other_intro"`       // 寻找的其他介绍
	IsStable              int                   `gorm:"column:is_stable;type:tinyint;not null;default 0" json:"is_stable"`                           // 是否有常住 1.是 2.否
	IsFake                int                   `gorm:"column:is_fake;type:tinyint;not null;default 2" json:"is_fake"`                               // 是否为假用户 1.是 2.否
	CreateTime            int                   `gorm:"column:create_time;type:int;not null;default 0;autoCreateTime" json:"create_time"`            // 创建时间
	UpdateTime            int                   `gorm:"column:update_time;type:int;not null;default 0;autoUpdateTime" json:"update_time"`            // 更新时间
	DeleteTime            soft_delete.DeletedAt `gorm:"column:delete_time;type:int;not null;default 0;" json:"-"`                                    // 删除时间
	ProfileTags           []*ProfileTag         `gorm:"many2many:user_profile_tags;joinForeignKey:ProfileID;joinReferences:TagID" json:"tags"`
}

// 实现 sql.Scanner 接口，Scan 将 value 扫描至 Itemds
func (l *Itemds) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New(fmt.Sprint("Failed to unmarshal JSONB value:", value))
	}
	err := json.Unmarshal(bytes, l)
	return err
}

// 实现 driver.Valuer 接口，Value 返回 json value
func (l Itemds) Value() (driver.Value, error) {
	return json.Marshal(l)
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

// RequiredFields 获取必填字段
func (u *UserProfile) RequiredFields() []string {
	var requiredFields []string
	if u.Nickname == "" {
		requiredFields = append(requiredFields, "nickname")
	}
	if u.BodyType == 0 {
		requiredFields = append(requiredFields, "body_type")
	}
	if u.LocationCityId == 0 {
		requiredFields = append(requiredFields, "location_city_id")
	}
	if u.HomeLocationCountryId == 0 {
		requiredFields = append(requiredFields, "home_location_country_id")
	}
	if u.HomeLocationStateId == 0 {
		if utils.InArray(u.HomeLocationCountryId, HaveStateCountryIdList) {
			requiredFields = append(requiredFields, "home_location_state_id")
		}
	}
	if u.HomeLocationCityId == 0 {
		requiredFields = append(requiredFields, "home_location_city_id")
	}
	if u.Gender == 0 {
		requiredFields = append(requiredFields, "gender")
	}
	if u.FindGender == 0 {
		requiredFields = append(requiredFields, "find_gender")
	}
	if u.School == "" {
		requiredFields = append(requiredFields, "school")
	}
	if u.JobId == 0 {
		requiredFields = append(requiredFields, "job_id")
	}
	if u.JobName == "" {
		requiredFields = append(requiredFields, "job_name")
	}
	if u.EducationLevel == 0 {
		requiredFields = append(requiredFields, "education_level")
	}
	if u.Birth == 0 {
		requiredFields = append(requiredFields, "birth")
	}
	if u.IncomeType == 0 {
		requiredFields = append(requiredFields, "income_type")
	}
	if u.IncomeDisplay == 0 {
		requiredFields = append(requiredFields, "income_display")
	}
	if u.Email == "" {
		requiredFields = append(requiredFields, "email")
	}
	if u.Images == "" {
		requiredFields = append(requiredFields, "images")
	}
	if u.Height == 0 {
		requiredFields = append(requiredFields, "height")
	}
	if u.IsStable == 0 {
		requiredFields = append(requiredFields, "is_stable")
	}

	return requiredFields
}
