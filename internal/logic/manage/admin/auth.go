package admin

import (
	"context"
	"errors"
	"gorm.io/gorm"

	cache "ohayo/internal/cache/manage"
	"ohayo/internal/model"
	request "ohayo/internal/request/manage"
	response "ohayo/internal/response/manage"
	"ohayo/internal/service"
	"ohayo/pkg/utils"

	"github.com/golang-module/carbon/v2"
	"github.com/gookit/config/v2"
)

type AuthLogic struct {
	BaseLogic
}

// NewAuthLogic
// @Description:
// @param db
// @return *AuthLogic
// @since 2024-05-23 18:03:32
func NewAuthLogic(ctx context.Context, db *gorm.DB) *AuthLogic {
	return &AuthLogic{BaseLogic{ctx: ctx, db: db}}
}

// Login
// @Description: 登录
// @receiver l
// @param header
// @param loginInfo
// @return loginResp
// @since 2024-10-28 14:28:20
func (l *AuthLogic) Login(header request.HeaderManager, loginInfo *request.LoginReq) (loginResp response.LoginResp) {

	adminService := service.NewManageAdminService(l.ctx, l.db)

	adminInfo, err := adminService.GetAdminByUserName(loginInfo.UserName)
	if err != nil {
		l.AddError(err)
		return loginResp
	}

	// 校验密码是否正确
	password := adminService.GenerateAdminMd5Password(loginInfo.Password, adminInfo.Salt)
	if adminInfo.Password != password {
		l.AddError(errors.New("账号登录密码错误"))
		return loginResp
	}

	// 校验用户状态
	if adminInfo.Status == model.AdminStatusBan {
		l.AddError(errors.New("该账号已被禁用"))
		return loginResp
	}

	err = adminService.UpdateLoginInfo(&model.ManageAdmin{
		ID:            adminInfo.ID,
		LastLoginIP:   header.Ip,
		LastLoginTime: int(carbon.Now(carbon.UTC).Timestamp()),
	})
	if err != nil {
		l.SetSysError(errors.New(`更新账号数据失败`))
		return loginResp
	}

	// /生成Token
	jwtSalt := config.String("token_jwt_salt.manage", "")
	token, err := adminService.AuthJwtEncode(adminInfo.ID, adminInfo.UserName, jwtSalt)
	if err != nil {
		l.SetSysError(err)
		return loginResp
	}

	err = cache.NewAdminToken(l.ctx).SetToken(adminInfo.ID, token)
	if err != nil {
		l.SetSysError(errors.New(`写入账号Token失败`))
		return loginResp
	}

	loginResp.Token = token
	loginResp.Id = adminInfo.ID
	loginResp.IsSuperAdmin = adminInfo.IsSuperadmin
	return loginResp
}

// Logout
// @Description: 退出登录
// @receiver l
// @param adminId
// @since 2024-10-28 14:28:11
func (l *AuthLogic) Logout(adminId int) {

	// 删除Token
	if err := cache.NewAdminToken(l.ctx).DeleteToken(adminId); err != nil {
		l.AddError(err)
		return
	}

	// 删除权限缓存
	if err := cache.NewAuth(l.ctx).DelAdminAuthCache(adminId); err != nil {
		l.AddError(err)
		return
	}
}

// Register
// @Description: 管理员注册
// @receiver l
// @param header
// @param registerInfo
// @return registerResp
// @since 2025-04-10 10:15:00
func (l *AuthLogic) Register(header request.HeaderManager, registerInfo *request.RegisterReq) (registerResp response.RegisterResp) {
	adminService := service.NewManageAdminService(l.ctx, l.db)

	// 验证用户名是否已存在
	exist, err := adminService.CheckUserNameExist(registerInfo.UserName)
	if err != nil {
		l.AddError(err)
		return registerResp
	}
	if exist {
		l.AddError(errors.New("用户名已存在"))
		return registerResp
	}

	// 生成盐值和密码
	salt := utils.RandStringRunes(6)
	password := adminService.GenerateAdminMd5Password(registerInfo.Password, salt)

	// 创建管理员
	admin := &model.ManageAdmin{
		UserName:      registerInfo.UserName,
		NickName:      registerInfo.UserName,
		Password:      password,
		Salt:          salt,
		IsSuperadmin:  1,
		Status:        model.AdminStatusNormal, // 正常状态
		LastLoginIP:   header.Ip,
		LastLoginTime: utils.UnixTs(),
	}

	adminId, err := adminService.CreateAdmin(admin)
	if err != nil {
		l.SetSysError(errors.New("创建管理员账号失败"))
		return registerResp
	}

	registerResp.Id = adminId
	return registerResp
}
