package consts

/**
@Description:
@Author: MingQun Zhang
@Date: 2023/5/19
**/

// 通用错误码
const SuccessCode = 0
const FailCode = 1000
const ReLoginCode = 2000
const MaintenanceCode = 3000

// APP错误码 从11000开始
// 支付相关
const UserProfileSubmitErrorCode = 11002
const SignUpActivityGenderLimitErrorCode = 11003
const UserProfileHasRequiredFieldsErrorCode = 11004 // 有必填的资料未填写
const SignUpActivityNoActiveErrorCode = 11005       // 活动不存在或已结束
const SignUpActivityNoActiveSignUpErrorCode = 11006 // 该活动已无法报名，去看看其他活动吧

// 后台错误码 从21000开始
// 后台-角色相关

// WEB错误码 从31000开始

// ErrMsgCodeMap 根据文本转
var ErrMsgCodeMap = map[string]int{
	"登录信息异常,请重新登录":      ReLoginCode,
	"请勿重复提交个人信息":        UserProfileSubmitErrorCode,
	"此性别报名人数已达上限":       SignUpActivityGenderLimitErrorCode,
	"报名已结束期待下次参与":       SignUpActivityGenderLimitErrorCode,
	"有必填的资料未填写":         UserProfileHasRequiredFieldsErrorCode,
	"活动截止报名或已结束 无法报名":   SignUpActivityNoActiveErrorCode,
	"该活动已无法报名，去看看其他活动吧": SignUpActivityNoActiveSignUpErrorCode,
}
