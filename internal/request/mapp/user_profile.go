package mapp

// SubmitProfileReq
// @Description: 提交个人信息（包括手机号、昵称、头像等）
// @since 2024-09-12 18:44:28
type SubmitProfileReq struct {
	Nickname   string   `json:"nickname" validate:"required|min=2|max=15" message:"required:昵称不能为空|min:昵称长度不能小于2个字符|max:昵称长度不能大于15个字符"`       // 昵称
	Gender     int      `json:"gender" validate:"required|in=1,2" message:"required:性别不能为空|in:性别必须为1或2"`                                      // 性别 // 1.男 2.女
	FindGender int      `json:"find_gender" validate:"required|in=1,2" message:"required:想找对象的性别不能为空|in:想找对象的性别必须为1或2"`                       // 想找对象的性别 // 1.男 2.女
	School     string   `json:"school" validate:"required|min=4|max=100" message:"required:毕业学校不能为空|min:毕业学校长度不能小于2个字符|max:毕业学校长度不能大于100个字符"` // 毕业学校
	JobType    int      `json:"job_type" validate:"required|in=1,2,3,4,5,6,7" message:"required:工作类型不能为空|in:工作类型必须为1、2、3、4、5、6、7"`            // 工作类型 // 1.it/通信 2.金融 3.咨询 4.制造业 5.服务业 6.自营业 7.其他
	EducationLevel  int      `json:"education_level" validate:"required|in=1,2,3,4" message:"required:学历不能为空|in:学历必须为1、2、3、4"`                           // 学历 1.大学本科 2.硕士 3.博士 4.其他
	BirthYear  int      `json:"birth_year" validate:"required|min:1900|max:2100"`                                                             // 出生年份
	BirthMonth int      `json:"birth_month" validate:"required|min:1|max:12"`                                                                 // 出生月份
	BirthDay   int      `json:"birth_day" validate:"required|min:1|max:31"`                                                                   // 出生日期
	IncomeType int      `json:"income_type" validate:"required|in=1,2,3,4" message:"required:收入类别不能为空|in:收入类别必须为1、2、3、4"`                     // 收入类别 1.无收入 2.1-414万日元 3.414元-600万日元 4.6001-850万日元 5.851-1000万日元 6.1001-1500万日元 7. 1501-2000万日元 8. 2000元以上
	Phone      string   `json:"phone" validate:"required|min=10|max=20" message:"required:手机号不能为空|min:手机号长度不能小于10个字符|max:手机号长度不能大于20个字符"`     // 手机号
	Images     []string `json:"images" validate:"required|min=2|max=5" message:"required:图片不能为空|min:图片数量不能小于2张|max:图片数量不能大于5张"`               // 个人图片列表 2-5张
	Remark     string   `json:"remark"`                                                                                                       // 补充说明
	UserId     int      `-`                                                                                                                   // 用户ID
}
