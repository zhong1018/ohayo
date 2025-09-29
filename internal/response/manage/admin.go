package manage

// @Title:
// @Author: MingQun Zhang
// @Date: 2024/5/31 17:51

type LoginResp struct {
	Id           int      `json:"-"` // 管理员ID
	Token        string   `json:"token"`
	IsSuperAdmin int      `json:"is_superadmin"` // 是否超管 1是 2否
	MenuList     []string `json:"menu_list"`     // 菜单列表
}

// AdminInfoResp
// @Description: 管理员信息
// @since 2024-06-11 11:56:14
type AdminInfoResp struct {
	Id           int    `json:"id"`            // 管理员ID
	UserName     string `json:"user_name"`     // 管理员用户名
	NickName     string `json:"nick_name"`     // 管理员昵称
	IsSuperAdmin int    `json:"is_superadmin"` // 是否超级管理员 1是 2否
}

// AdminSimpleDetailResp
// @Description: 管理员简单列表
// @since 2024-11-28 21:55:17
type AdminSimpleDetailResp struct {
	ID       int    `json:"id"`
	NickName string `json:"nick_name"`
}
