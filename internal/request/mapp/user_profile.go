package mapp

import "ohayo/internal/model"

// SubmitProfileReq
// @Description: 提交个人信息（包括邮箱、昵称、个人图片等个人信息1）
// @since 2024-09-12 18:44:28
type SubmitProfileReq struct {
	Nickname              string       `json:"nickname" validate:"required|min_len:2|max_len:15" message:"required:昵称不能为空|min_len:昵称长度不能小于2个字符|max_len:昵称长度不能大于15个字符"`                             // 昵称
	BodyType              int          `json:"body_type" validate:"required|in:1,2,3,4" message:"required:体型不能为空|in:体型必须为1、2、3、4"`                                                                 // 体型 1.纤瘦、2.标准、3.微胖、4.健硕
	PersonalityType       int          `json:"personality_type" validate:"-|in:1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16" message:"in:人格类型必须为1至16"`                                                   // 人格类型 1.INTJ 2.INTP 3.ENTJ 4.ENTP 5.INFJ 6.INFP 7.ENFJ 8.ENFP 9.ISTJ 10.ISFJ 11.ESTJ 12.ESFJ 13.ISTP 14.ISFP 15.ESTP 16.ESFP
	LocationCityId        int          `json:"location_city_id" validate:"required" message:"required:当前居住日本城市id不能为空"`                                                                             // 当前居住日本城市id
	HomeLocationCountryId int          `json:"home_location_country_id" validate:"required" message:"required:家乡国家id不能为空"`                                                                         // 家乡国家id
	HomeLocationStateId   int          `json:"home_location_state_id" validate:"required_if:HomeLocationCountryId,1,757,1517,2197,2356,4031" message:"required:家乡省份id不能为空"`                        // 家乡省份id
	HomeLocationCityId    int          `json:"home_location_city_id" validate:"required" message:"required:家乡城市id不能为空"`                                                                            // 家乡城市id
	FindLocationCityIds   model.Itemds `json:"find_location_city_ids" validate:"-|max_len:4" message:"max:想找对象的日本城市id数量不能大于4个"`                                                                    // 想找对象的日本城市id
	FindEducationLevels   model.Itemds `json:"find_education_levels" validate:"-|max_len:4" message:"max:寻找的学历列表数量不能大于4个"`                                                                         // 寻找的学历列表 1.大学本科 2.硕士 3.博士 5.专科
	FindBodyTypes         model.Itemds `json:"find_body_types" validate:"-|max_len:4" message:"max:寻找的体型列表数量不能大于4个"`                                                                               // 寻找的体型列表
	FindOtherIntro        string       `json:"find_other_intro" validate:"-|min_len:1|max_len:500" message:"min_len:寻找的其他介绍长度不能小于1个字符|max_len:寻找的其他介绍长度不能大于500个字符"`                                // 寻找的其他介绍
	Gender                int          `json:"gender" validate:"required|in:1,2" message:"required:性别不能为空|in:性别必须为1或2"`                                                                            // 性别 // 1.男 2.女
	FindGender            int          `json:"find_gender" validate:"required|in:1,2" message:"required:想找对象的性别不能为空|in:想找对象的性别必须为1或2"`                                                             // 想找对象的性别 // 1.男 2.女
	School                string       `json:"school" validate:"required|min_len:4|max_len:100" message:"required:毕业学校不能为空|min_len:毕业学校长度不能小于4个字符|max_len:毕业学校长度不能大于100个字符"`                       // 毕业学校
	JobId                 int          `json:"job_id" validate:"required" message:"required:工作id不能为空"`                                                                                             // 职业配置id
	JobName               string       `json:"job_name" validate:"required|min_len:2|max_len:10" message:"required:工作名称不能为空|min_len:工作名称长度不能小于2个字符|max_len:工作名称长度不能大于10个字符"`                       // 职业名称 只有其他的职业可以填写自定义 其他必须和配置一致
	EducationLevel        int          `json:"education_level" validate:"required|in:1,2,3,4,5" message:"required:学历不能为空|in:学历必须为1、2、3、4、5"`                                                       // 学历 1.大学本科 2.硕士 3.博士 4.其他 5.大专
	Birth                 int          `json:"birth" validate:"required" message:"required:出生时间不能为空"`                                                                                              // 出生时间戳
	IncomeType            int          `json:"income_type" validate:"required|in:1,2,3,4,5,6,7,8" message:"required:收入类别不能为空|in:收入类别必须为1、2、3、4、5、6、7、8"`                                           // 收入类别 1.无收入 2.1-414万日元 3.414元-600万日元 4.6001-850万日元 5.851-1000万日元 6.1001-1500万日元 7. 1501-2000万日元 8. 2000元以上
	IncomeDisplay         int          `json:"income_display" validate:"required|in:1,2" message:"required:是否展示收入不能为空|in:是否展示收入必须为1或2"`                                                            // 是否展示收入 1.展示 2.不展示
	Email                 string       `json:"email" validate:"required|min_len:6|max_len:100|email" message:"required:邮箱不能为空|min_len:邮箱长度不能小于6个字符|max_len:邮箱长度不能大于100个字符|email:邮箱格式错误"`           // 邮箱
	Images                []string     `json:"images" validate:"required|min_len:1|max_len:6" message:"required:图片不能为空|min_len:图片数量不能小于1张|max_len:图片数量不能大于6张"`                                     // 个人图片列表 1-6张
	Intro                 string       `json:"intro" validate:"-|min_len:15|max_len:500" message:"min_len:个人介绍长度不能小于15个字符|max_len:个人介绍长度不能大于500个字符"`                                               // 个人介绍
	Height                int          `json:"height" validate:"required|min:140|max:250" message:"required:身高不能为空|min:身高不能小于√|max:身高不能大于250cm"`                                                   // 身高
	LifeIntro             string       `json:"life_intro" validate:"min_len:15|max_len:500" message:"min_len:生活介绍长度不能小于15个字符|max_len:生活介绍长度不能大于500个字符"`                                            // 生活介绍
	HobbyIntro            string       `json:"hobby_intro" validate:"min_len:15|max_len:500" message:"min_len:性格与兴趣爱好长度不能小于15个字符|max_len:性格与兴趣爱好长度不能大于500个字符"`                                     // 性格与兴趣爱好
	LifeStyleIntro        string       `json:"life_style_intro" validate:"min_len:15|max_len:500" message:"min_len:生活方式与习惯长度不能小于15个字符|max_len:生活方式与习惯长度不能大于500个字符"`                                // 生活方式与习惯
	FindAgeMin            int          `json:"find_age_min" validate:"-|min:18|max:60|lt_field:FindAgeMax" message:"min:寻找的年龄下限不能小于18岁|max:寻找的年龄下限不能大于60岁|lt_field:寻找的年龄下限需要小于寻找的年龄上限"`            // 寻找的年龄下限
	FindAgeMax            int          `json:"find_age_max" validate:"-|min:18|max:60" message:"min:寻找的年龄上限不能小于18岁|max:寻找的年龄上限不能大于60岁"`                                                            // 寻找的年龄上限
	FindHeightMin         int          `json:"find_height_min" validate:"-|min:140|max:250|lt_field:FindHeightMax" message:"min:寻找的身高下限不能小于140cm|max:寻找的身高下限不能大于250cm|lt_field:寻找的身高下限要小于寻找的身高上限"` // 寻找的身高下限
	FindHeightMax         int          `json:"find_height_max" validate:"-|min:140|max:250" message:"min:寻找的身高下限不能小于140cm|max:寻找的身高上限不能大于250cm"`                                                   // 寻找的身高上限
	ExperienceTags        []int        `json:"experience_tags" validate:"-|max_len:5" message:"max:经历标签数量不能大于5个"`                                                                                  // 经历标签id
	InterestTags          []int        `json:"interest_tags" validate:"-|max_len:5" message:"max:兴趣标签数量不能大于5个"`                                                                                    // 兴趣标签id
	LoveExpectationTags   []int        `json:"love_expectation_tags" validate:"-|max_len:5" message:"max:恋爱期待标签数量不能大于5个"`                                                                          // 恋爱期待标签id
	LifeStyleTags         []int        `json:"life_style_tags" validate:"-|max_len:5" message:"max:生活方式标签数量不能大于5个"`                                                                                // 生活方式标签id
	IsStable              int          `json:"is_stable" validate:"required|in:1,2" message:"required:是否有常住不能为空|in:是否有常住必须为1或2"`                                                                   // 是否有永住 1.是 2.否
	UserId                int          `json:"-"`                                                                                                                                                  // 用户ID
}

type UpdateProfileReq struct {
	Nickname              string       `json:"nickname" validate:"required|min_len:2|max_len:15" message:"required:昵称不能为空|min_len:昵称长度不能小于2个字符|max_len:昵称长度不能大于15个字符"`                             // 昵称
	BodyType              int          `json:"body_type" validate:"required|in:1,2,3,4" message:"required:体型不能为空|in:体型必须为1、2、3、4"`                                                                 // 体型 1.纤瘦、2.标准、3.微胖、4.健硕
	PersonalityType       int          `json:"personality_type" validate:"-|in:1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16" message:"in:人格类型必须为1至16"`                                                   // 人格类型 1.INTJ 2.INTP 3.ENTJ 4.ENTP 5.INFJ 6.INFP 7.ENFJ 8.ENFP 9.ISTJ 10.ISFJ 11.ESTJ 12.ESFJ 13.ISTP 14.ISFP 15.ESTP 16.ESFP
	LocationCityId        int          `json:"location_city_id" validate:"required" message:"required:当前居住日本城市id不能为空"`                                                                             // 当前居住日本城市id
	HomeLocationCountryId int          `json:"home_location_country_id" validate:"required" message:"required:家乡国家id不能为空"`                                                                         // 家乡国家id
	HomeLocationStateId   int          `json:"home_location_state_id" validate:"required_if:HomeLocationCountryId,1,757,1517,2197,2356,4031" message:"required:家乡省份id不能为空"`                        // 家乡省份id
	HomeLocationCityId    int          `json:"home_location_city_id" validate:"required" message:"required:家乡城市id不能为空"`                                                                            // 家乡城市id
	FindLocationCityIds   model.Itemds `json:"find_location_city_ids" validate:"-|max_len:4" message:"max:想找对象的日本城市id数量不能大于4个"`                                                                    // 想找对象的日本城市id
	FindEducationLevels   model.Itemds `json:"find_education_levels" validate:"-|max_len:4" message:"max:寻找的学历列表数量不能大于4个"`                                                                         // 寻找的学历列表 1.大学本科 2.硕士 3.博士 5.专科
	FindBodyTypes         model.Itemds `json:"find_body_types" validate:"-|max_len:4" message:"max:寻找的体型列表数量不能大于4个"`                                                                               // 寻找的体型列表
	FindOtherIntro        string       `json:"find_other_intro" validate:"-|min_len:1|max_len:500" message:"min_len:寻找的其他介绍长度不能小于1个字符|max_len:寻找的其他介绍长度不能大于500个字符"`                                // 寻找的其他介绍
	FindGender            int          `json:"find_gender" validate:"required|in:1,2" message:"required:想找对象的性别不能为空|in:想找对象的性别必须为1或2"`                                                             // 想找对象的性别 // 1.男 2.女
	School                string       `json:"school" validate:"required|min_len:4|max_len:100" message:"required:毕业学校不能为空|min_len:毕业学校长度不能小于4个字符|max_len:毕业学校长度不能大于100个字符"`                       // 毕业学校
	JobId                 int          `json:"job_id" validate:"required" message:"required:工作id不能为空"`                                                                                             // 职业配置id
	JobName               string       `json:"job_name" validate:"required|min_len:2|max_len:10" message:"required:工作名称不能为空|min_len:工作名称长度不能小于2个字符|max_len:工作名称长度不能大于10个字符"`                       // 职业名称 只有其他的职业可以填写自定义 其他必须和配置一致
	EducationLevel        int          `json:"education_level" validate:"required|in:1,2,3,4,5" message:"required:学历不能为空|in:学历必须为1、2、3、4、5"`                                                       // 学历 1.大学本科 2.硕士 3.博士 4.其他 5.大专
	IncomeType            int          `json:"income_type" validate:"required|in:1,2,3,4,5,6,7,8" message:"required:收入类别不能为空|in:收入类别必须为1、2、3、4、5、6、7、8"`                                           // 收入类别 1.无收入 2.1-414万日元 3.414元-600万日元 4.6001-850万日元 5.851-1000万日元 6.1001-1500万日元 7. 1501-2000万日元 8. 2000元以上
	IncomeDisplay         int          `json:"income_display" validate:"required|in:1,2" message:"required:是否展示收入不能为空|in:是否展示收入必须为1或2"`                                                            // 是否展示收入 1.展示 2.不展示
	Email                 string       `json:"email" validate:"required|min_len:6|max_len:100|email" message:"required:邮箱不能为空|min_len:邮箱长度不能小于6个字符|max_len:邮箱长度不能大于100个字符|email:邮箱格式错误"`           // 邮箱
	Images                []string     `json:"images" validate:"required|min_len:1|max_len:6" message:"required:图片不能为空|min_len:图片数量不能小于1张|max_len:图片数量不能大于6张"`                                     // 个人图片列表 1-6张
	Intro                 string       `json:"intro" validate:"-|min_len:15|max_len:500" message:"min_len:个人介绍长度不能小于15个字符|max_len:个人介绍长度不能大于500个字符"`                                               // 个人介绍
	Height                int          `json:"height" validate:"required|min:140|max:250" message:"required:身高不能为空|min:身高不能小于√|max:身高不能大于250cm"`                                                   // 身高
	LifeIntro             string       `json:"life_intro" validate:"min_len:15|max_len:500" message:"min_len:生活介绍长度不能小于15个字符|max_len:生活介绍长度不能大于500个字符"`                                            // 生活介绍
	HobbyIntro            string       `json:"hobby_intro" validate:"min_len:15|max_len:500" message:"min_len:性格与兴趣爱好长度不能小于15个字符|max_len:性格与兴趣爱好长度不能大于500个字符"`                                     // 性格与兴趣爱好
	LifeStyleIntro        string       `json:"life_style_intro" validate:"min_len:15|max_len:500" message:"min_len:生活方式与习惯长度不能小于15个字符|max_len:生活方式与习惯长度不能大于500个字符"`                                // 生活方式与习惯
	FindAgeMin            int          `json:"find_age_min" validate:"-|min:18|max:60|lt_field:FindAgeMax" message:"min:寻找的年龄下限不能小于18岁|max:寻找的年龄下限不能大于60岁|lt_field:寻找的年龄下限需要小于寻找的年龄上限"`            // 寻找的年龄下限
	FindAgeMax            int          `json:"find_age_max" validate:"-|min:18|max:60" message:"min:寻找的年龄上限不能小于18岁|max:寻找的年龄上限不能大于60岁"`                                                            // 寻找的年龄上限
	FindHeightMin         int          `json:"find_height_min" validate:"-|min:140|max:250|lt_field:FindHeightMax" message:"min:寻找的身高下限不能小于140cm|max:寻找的身高下限不能大于250cm|lt_field:寻找的身高下限要小于寻找的身高上限"` // 寻找的身高下限
	FindHeightMax         int          `json:"find_height_max" validate:"-|min:140|max:250" message:"min:寻找的身高下限不能小于140cm|max:寻找的身高上限不能大于250cm"`                                                   // 寻找的身高上限
	ExperienceTags        []int        `json:"experience_tags" validate:"-|max_len:5" message:"max:经历标签数量不能大于5个"`                                                                                  // 经历标签id
	InterestTags          []int        `json:"interest_tags" validate:"-|max_len:5" message:"max:兴趣标签数量不能大于5个"`                                                                                    // 兴趣标签id
	LoveExpectationTags   []int        `json:"love_expectation_tags" validate:"-|max_len:5" message:"max:恋爱期待标签数量不能大于5个"`                                                                          // 恋爱期待标签id
	LifeStyleTags         []int        `json:"life_style_tags" validate:"-|max_len:5" message:"max:生活方式标签数量不能大于5个"`                                                                                // 生活方式标签id
	IsStable              int          `json:"is_stable" validate:"required|in:1,2" message:"required:是否有常住不能为空|in:是否有常住必须为1或2"`                                                                   // 是否有永住 1.是 2.否
	UserId                int          `json:"-"`                                                                                                                                                  // 用户ID
}

// FakeSubmitProfileReq
// @Description: 提交个人信息（包括邮箱、昵称、个人图片等个人信息）
// @since 2024-09-12 18:44:28
type FakeSubmitProfileReq struct {
	List []FakerUserProfile `json:"list" validate:"required" message:"required:用户列表不能为空"` // 用户信息列表
}

type FakerUserProfile struct {
	Nickname       string   `json:"nickname" validate:"required|min_len:2|max_len:15" message:"required:昵称不能为空|min_len:昵称长度不能小于2个字符|max_len:昵称长度不能大于15个字符"`                   // 昵称
	Gender         int      `json:"gender" validate:"required|in:1,2" message:"required:性别不能为空|in:性别必须为1或2"`                                                                  // 性别 // 1.男 2.女
	FindGender     int      `json:"find_gender" validate:"required|in:1,2" message:"required:想找对象的性别不能为空|in:想找对象的性别必须为1或2"`                                                   // 想找对象的性别 // 1.男 2.女
	School         string   `json:"school" validate:"required|min_len:4|max_len:100" message:"required:毕业学校不能为空|min_len:毕业学校长度不能小于4个字符|max_len:毕业学校长度不能大于100个字符"`             // 毕业学校
	JobId          int      `json:"job_id" validate:"required" message:"required:工作id不能为空"`                                                                                   // 职业配置id
	JobName        string   `json:"job_name" validate:"required|min_len:2|max_len:10" message:"required:工作名称不能为空|min_len:工作名称长度不能小于2个字符|max_len:工作名称长度不能大于10个字符"`             // 职业名称 只有其他的职业可以填写自定义 其他必须和配置一致
	EducationLevel int      `json:"education_level" validate:"required|in:1,2,3,4" message:"required:学历不能为空|in:学历必须为1、2、3、4"`                                                 // 学历 1.大学本科 2.硕士 3.博士 4.其他
	Birth          int      `json:"birth" validate:"required" message:"required:出生时间不能为空"`                                                                                    // 出生时间戳
	IncomeType     int      `json:"income_type" validate:"required|in:1,2,3,4,5,6,7,8" message:"required:收入类别不能为空|in:收入类别必须为1、2、3、4、5、6、7、8"`                                 // 收入类别 1.无收入 2.1-414万日元 3.414元-600万日元 4.6001-850万日元 5.851-1000万日元 6.1001-1500万日元 7. 1501-2000万日元 8. 2000元以上
	Email          string   `json:"email" validate:"required|min_len:6|max_len:100|email" message:"required:邮箱不能为空|min_len:邮箱长度不能小于6个字符|max_len:邮箱长度不能大于100个字符|email:邮箱格式错误"` // 邮箱
	Images         []string `json:"images" validate:"required|min_len:1|max_len:6" message:"required:图片不能为空|min_len:图片数量不能小于1张|max_len:图片数量不能大于6张"`                           // 个人图片列表 2-5张
	Intro          string   `json:"intro" validate:"min_len:15|max_len:500" message:"min_len:个人介绍长度不能小于15个字符|max_len:个人介绍长度不能大于500个字符"`                                       // 个人介绍
	Tags           []string `json:"tags"`                                                                                                                                     // 标签列表
	UserId         int      `json:"-"`                                                                                                                                        // 用户ID
}
