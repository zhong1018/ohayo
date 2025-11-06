package admin

import (
	"context"
	"gorm.io/gorm"

	response "ohayo/internal/response/manage"
	"ohayo/internal/service"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2024/5/31 17:37

type AdminLogic struct {
	BaseLogic
}

// NewAdminLogic
// @Description:
// @param db
// @return *AuthLogic
// @since 2024-05-23 18:03:32
func NewAdminLogic(ctx context.Context, db *gorm.DB) *AdminLogic {
	return &AdminLogic{BaseLogic{ctx: ctx, db: db}}
}

// GetAdminInfo
// @Description: 获取管理员信息
// @receiver l
// @param adminId
// @return adminInfoResp
// @since 2024-06-11 11:57:15
func (l *AdminLogic) GetAdminInfo(adminId int) (adminInfoResp response.AdminInfoResp) {

	adminInfo, err := service.NewManageAdminService(l.ctx, l.db).GetAdminById(adminId)
	if err != nil {
		l.AddError(err)
		return adminInfoResp
	}

	adminInfoResp = response.AdminInfoResp{
		Id:           adminInfo.ID,
		UserName:     adminInfo.UserName,
		NickName:     adminInfo.NickName,
		IsSuperAdmin: adminInfo.IsSuperadmin,
	}

	return adminInfoResp
}
