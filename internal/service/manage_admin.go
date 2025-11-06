package service

import (
	"context"
	"errors"
	"strconv"

	"ohayo/internal/model"
	"ohayo/pkg/crypter"
	"ohayo/pkg/jwt_encryption"
	"ohayo/pkg/utils"

	"github.com/golang-jwt/jwt/v4"
	"gorm.io/gorm"
)

// ManageAdminService 管理后台管理员服务
type ManageAdminService struct {
	BaseService
}

// NewManageAdminService 创建新的 ManageAdminService 实例
func NewManageAdminService(ctx context.Context, db *gorm.DB) *ManageAdminService {
	return &ManageAdminService{BaseService: BaseService{ctx: ctx, db: db}}
}

// AuthJwtValid 验证 JWT token 并返回管理员 ID 和名称
func (s *ManageAdminService) AuthJwtValid(tokenString, salt string) (int, string, error) {
	authMap, err := jwt_encryption.JwtDecode(tokenString, salt)
	if err != nil {
		return 0, "", err
	}
	id, _ := strconv.Atoi(utils.Strval(authMap["id"]))
	name := utils.Strval(authMap["name"])
	return id, name, nil
}

// AuthJwtEncode 生成 JWT token
func (s *ManageAdminService) AuthJwtEncode(adminId int, adminName string, salt string) (string, error) {
	return jwt_encryption.JwtEncode(jwt.MapClaims{
		"id":   adminId,
		"name": adminName,
		"time": utils.UnixTs(),
	}, salt)
}

// GenerateAdminMd5Password 生成管理员 MD5 密码
func (s *ManageAdminService) GenerateAdminMd5Password(password, salt string) string {
	md5Password := crypter.Md5Hash(crypter.Md5Hash(password) + salt)
	return md5Password
}

// ManageAdminSearchParam 查询参数
type ManageAdminSearchParam struct {
	ID       int
	IDs      []int
	UserName string
	Status   int

	UnScoped bool // 是否包含软删除数据
}

// getDbByFilter 根据查询条件构建db
func (s *ManageAdminService) getDbByFilter(param *ManageAdminSearchParam) *gorm.DB {
	db := s.db.Model(&model.ManageAdmin{})
	if param.UnScoped {
		db = db.Unscoped()
	}
	if param.ID > 0 {
		db = db.Where("id = ?", param.ID)
	}
	if len(param.IDs) > 0 {
		db = db.Where("id IN ?", param.IDs)
	}
	if param.UserName != "" {
		db = db.Where("user_name = ?", param.UserName)
	}
	if param.Status > 0 {
		db = db.Where("status = ?", param.Status)
	}
	return db
}

// get 获取单个管理员信息
func (s *ManageAdminService) get(param *ManageAdminSearchParam) (*model.ManageAdmin, error) {
	var result model.ManageAdmin
	err := s.getDbByFilter(param).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// List 分页获取管理员列表
func (s *ManageAdminService) List(param *ManageAdminSearchParam) ([]*model.ManageAdmin, error) {
	var results []*model.ManageAdmin
	db := s.getDbByFilter(param)
	err := db.Find(&results).Error
	if err != nil {
		return nil, err
	}
	return results, nil
}

// create 创建新管理员
func (s *ManageAdminService) create(admin *model.ManageAdmin) (int, error) {
	// 插入数据库
	err := s.db.Create(admin).Error
	if err != nil {
		return 0, err
	}

	return admin.ID, nil
}

// Update 更新管理员信息
func (s *ManageAdminService) update(param *ManageAdminSearchParam, updates map[string]interface{}) error {
	return s.getDbByFilter(param).Updates(updates).Error
}

// Delete 删除管理员（软删除）
func (s *ManageAdminService) delete(param *ManageAdminSearchParam) error {
	return s.getDbByFilter(param).Delete(&model.ManageAdmin{}).Error
}

// CheckUserNameExist 检查用户名是否已存在
func (s *ManageAdminService) CheckUserNameExist(userName string) (bool, error) {
	_, err := s.get(&ManageAdminSearchParam{
		UserName: userName,
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// GetAdminById 根据ID获取管理员信息
func (s *ManageAdminService) GetAdminById(adminId int) (*model.ManageAdmin, error) {
	return s.get(&ManageAdminSearchParam{ID: adminId})
}

// GetAdminByUserName 根据用户名获取管理员信息
func (s *ManageAdminService) GetAdminByUserName(userName string) (*model.ManageAdmin, error) {
	return s.get(&ManageAdminSearchParam{UserName: userName})
}

// GetAdminByIds 根据IDs获取多个管理员
func (s *ManageAdminService) GetAdminByIds(adminIds []int) ([]*model.ManageAdmin, error) {
	if len(adminIds) == 0 {
		return nil, nil
	}
	return s.List(&ManageAdminSearchParam{IDs: adminIds})
}

// UpdateLoginInfo 更新管理员登录信息
func (s *ManageAdminService) UpdateLoginInfo(info *model.ManageAdmin) error {
	timeNow := utils.UnixTs()
	updateData := map[string]interface{}{
		"last_login_ip":   info.LastLoginIP,
		"last_login_time": timeNow,
		"update_time":     timeNow,
	}
	return s.update(&ManageAdminSearchParam{ID: info.ID}, updateData)
}

// CreateAdmin 创建管理员接口封装
func (s *ManageAdminService) CreateAdmin(admin *model.ManageAdmin) (int, error) {
	return s.create(admin)
}
