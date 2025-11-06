package mapp

import "ohayo/internal/model"

type UserProfileResp struct {
	Nickname                string              `json:"nickname"`                   // 昵称
	Height                  int                 `json:"height"`                     // 身高
	BodyType                int                 `json:"body_type"`                  // 体型 1.纤瘦、2.标准、3.微胖、4.健硕
	PersonalityType         int                 `json:"personality_type"`           // 人格类型 1.INTJ 2.INTP 3.ENTJ 4.ENTP 5.INFJ 6.INFP 7.ENFJ 8.ENFP 9.ISTJ 10.ISFJ 11.ESTJ 12.ESFJ 13.ISTP 14.ISFP 15.ESTP 16.ESFP
	LocationCityInfo        *LocationInfoItem   `json:"location_city_info"`         // 当前居住日本城市信息
	HomeLocationCountryInfo *LocationInfoItem   `json:"home_location_country_info"` // 家乡国家信息
	HomeLocationStateInfo   *LocationInfoItem   `json:"home_location_state_info"`   // 家乡省份信息
	HomeLocationCityInfo    *LocationInfoItem   `json:"home_location_city_info"`    // 家乡城市信息
	Gender                  int                 `json:"gender"`                     // 性别 性别 1.男 2.女
	FindGender              int                 `json:"find_gender"`                // 找的性别 性别 1.男 2.女
	School                  string              `json:"school"`                     // 学校
	JobId                   int                 `json:"job_id"`                     // 职业ID
	JobName                 string              `json:"job_name"`                   // 职业名称
	EducationLevel          int                 `json:"education_level"`            // 学历等级 学历 1.大学本科 2.硕士 3.博士 4.其他 5.大专
	Birth                   int                 `json:"birth"`                      // 出生日期
	IncomeType              int                 `json:"income_type"`                // 收入类型 1.1000元以下 2.1000-2000元 3.2000-3000元 4.3000-5000元 5.5000元以上
	IncomeDisplay           int                 `json:"income_display"`             // 是否展示收入 1.展示 2.不展示
	IsStable                int                 `json:"is_stable"`                  // 是否有永住 1.是 2.否
	Email                   string              `json:"email"`                      // 邮箱
	Images                  []string            `json:"images"`                     // 图片URL列表
	Intro                   string              `json:"intro"`                      // 个人介绍
	LifeIntro               string              `json:"life_intro"`                 // 生活近况与家庭背景
	HobbyIntro              string              `json:"hobby_intro"`                // 性格与兴趣爱好
	LifeStyleIntro          string              `json:"life_style_intro"`           // 生活方式与习惯
	FindLocationCityInfos   []*LocationInfoItem `json:"find_location_city_ids"`     // 希望对方地址(日本城市列表)
	FindAgeMin              int                 `json:"find_age_min"`               // 寻找的年龄下限
	FindAgeMax              int                 `json:"find_age_max"`               // 寻找的年龄上限
	FindHeightMin           int                 `json:"find_height_min"`            // 寻找的身高下限
	FindHeightMax           int                 `json:"find_height_max"`            // 寻找的身高上限
	FindBodyTypes           model.Itemds        `json:"find_body_types"`            // 寻找的体型列表
	FindEducationLevels     model.Itemds        `json:"find_education_levels"`      // 寻找的学历列表 大学本科 2.硕士 3.博士 5.专科
	FindOtherIntro          string              `json:"find_other_intro"`           // 寻找的其他介绍
	ExperienceTags          []*ProfileTagItem   `json:"experience_tags"`            // 经历标签
	InterestTags            []*ProfileTagItem   `json:"interest_tags"`              // 兴趣标签
	LoveExpectationTags     []*ProfileTagItem   `json:"love_expectation_tags"`      // 恋爱期待标签
	LifeStyleTags           []*ProfileTagItem   `json:"life_style_tags"`            // 生活方式标签
	RequiredFields          []string            `json:"required_fields"`            // 必填字段为空的字段列表
}

type ProfileTagItem struct {
	Id    int    `json:"id"`    // 标签ID
	Title string `json:"title"` // 标签名称
}
