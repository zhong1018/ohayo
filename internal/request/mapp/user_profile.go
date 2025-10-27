package mapp

// SubmitProfileReq
// @Description: 提交个人信息（包括邮箱、昵称、个人图片等个人信息）
// @since 2024-09-12 18:44:28
type SubmitProfileReq struct {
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
	Images         []string `json:"images" validate:"required|min_len:1|max_len:5" message:"required:图片不能为空|min_len:图片数量不能小于1张|max_len:图片数量不能大于5张"`                           // 个人图片列表 2-5张
	Intro          string   `json:"intro" validate:"min_len:15|max_len:500" message:"min_len:个人介绍长度不能小于15个字符|max_len:个人介绍长度不能大于500个字符"`                                                                          // 个人介绍
	Height         int      `json:"height" validate:"required|min:100|max:250" message:"required:身高不能为空|min:身高不能小于100cm|max:身高不能大于250cm"`                                                                          // 身高
	UserId         int      `json:"-"`                                                                                                                                        // 用户ID
}

type UpdateProfileReq struct {
	Nickname       string   `json:"nickname" validate:"min_len:2|max_len:15" message:"min_len:昵称长度不能小于2个字符|max_len:昵称长度不能大于15个字符"`                                                      // 昵称
	FindGender     int      `json:"find_gender" validate:"in:1,2" message:"in:想找对象的性别必须为1或2"`                                                                                           // 想找对象的性别 // 1.男 2.女
	School         string   `json:"school" validate:"min_len:4|max_len:100" message:"min_len:毕业学校长度不能小于4个字符|max_len:毕业学校长度不能大于100个字符"`                                                  // 毕业学校
	JobId          int      `json:"job_id"`                                                                                                                                             // 职业配置id
	JobName        string   `json:"job_name" validate:"required_unless:JobId,0|min_len:2|max_len:10" message:"required_unless:工作名称不能为空|min_len:工作名称长度不能小于2个字符|max_len:工作名称长度不能大于10个字符"` // 职业名称 只有其他的职业可以填写自定义 其他必须和配置一致
	EducationLevel int      `json:"education_level" validate:"in:1,2,3,4" message:"in:学历必须为1、2、3、4"`                                                                                    // 学历 1.大学本科 2.硕士 3.博士 4.其他
	IncomeType     int      `json:"income_type" validate:"in:1,2,3,4,5,6,7,8" message:"in:收入类别必须为1、2、3、4、5、6、7、8"`                                                                      // 收入类别 1.无收入 2.1-414万日元 3.414元-600万日元 4.6001-850万日元 5.851-1000万日元 6.1001-1500万日元 7. 1501-2000万日元 8. 2000元以上
	Email          string   `json:"email" validate:"min_len:6|max_len:100|email" message:"min_len:邮箱长度不能小于6个字符|max_len:邮箱长度不能大于100个字符|email:邮箱格式错误"`                                    // 邮箱
	Images         []string `json:"images" validate:"min_len:1|max_len:6" message:"min_len:图片数量不能小于1张|max_len:图片数量不能大于6张"`                                                              // 个人图片列表 2-5张
	Intro          string   `json:"intro" validate:"min_len:15|max_len:500" message:"min_len:个人介绍长度不能小于15个字符|max_len:个人介绍长度不能大于500个字符"`                                                                          // 个人介绍
	UserId         int      `json:"-"`                                                                                                                                                  // 用户ID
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
	Intro          string   `json:"intro" validate:"min_len:15|max_len:500" message:"min_len:个人介绍长度不能小于15个字符|max_len:个人介绍长度不能大于500个字符"`                                                                          // 个人介绍
	Tags           []string `json:"tags"`                                                                                                                                     // 标签列表
	UserId         int      `json:"-"`                                                                                                                                        // 用户ID
}
