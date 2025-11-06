package manage

// @Title:
// @Author: MingQun Zhang
// @Date: 2024/5/31 16:51

type LoginReq struct {
	UserName string `json:"user_name" validate:"required" message:"required:用户名不能为空"`
	Password string `json:"password" validate:"required" message:"required:密码不能为空"`
}
