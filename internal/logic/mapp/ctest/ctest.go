package ctest

import (
	"context"
	"fmt"
	"net/http"
	cache "ohayo/internal/cache/common"
	"os"
	"path/filepath"
	"strconv"

	"gorm.io/gorm"

	"github.com/gookit/config/v2"

	"ohayo/internal/model"
	request "ohayo/internal/request/mapp"
	response "ohayo/internal/response/mapp"
	"ohayo/internal/service"
)

// @Title:
// @UserProfileor: MingQun Zhang
// @Date: 2024/5/23 17:23

// CTestLogic
// @Description:
type CTestLogic struct {
	BaseLogic
}

// NewCTestLogic
// @Description:
// @param db
// @return *CTestLogic
// @since 2024-05-23 18:03:32
func NewCTestLogic(ctx context.Context, db *gorm.DB) *CTestLogic {
	return &CTestLogic{BaseLogic{ctx: ctx, db: db}}
}

// SubmitUserProfile
// @Description: 提交个人信息
// @since 2024-09-12 18:44:28
func (l *CTestLogic) CTestLogin(header request.HeaderManager, req request.LoginReq) (loginResp response.LoginResp) {

	userAuthService := service.NewCTestService(l.ctx, l.db)

	loginArgs := service.UserLoginArgs{
		IpCountry: header.IpCountry,
		Ip:        header.Ip,
		// DeviceUDID: header.DeviceUDID,
		DeviceUDID: req.WxCode,
		LoginType:  req.LoginType,
		WxCode:     req.WxCode,
		ClientType: header.ClientType,
		UserAgent:  header.UserAgent,
	}

	userInfo, isNewUser, isSysErr, err := userAuthService.CTestLogin(loginArgs)
	if err != nil {
		if isSysErr {
			l.SetSysError(err)
		} else {
			l.AddError(err)
		}

		return loginResp
	}

	userID := userInfo.ID
	var jwtKey, tokenType string
	switch loginArgs.LoginType {
	case model.LoginTypeWxWeb:
		jwtKey = "token_jwt_salt.wx_web"
		tokenType = cache.UserTokenTypeWxWeb
	case model.LoginTypeWxMiniApp:
		jwtKey = "token_jwt_salt.wx_mapp"
		tokenType = cache.UserTokenTypeMiniApp
	}

	// 生成Token
	jwtSalt := config.String(jwtKey, "")
	token, err := service.NewUserAuthService(l.ctx, l.db).AuthJwtEncode(userID, true, jwtSalt)
	if err != nil {
		l.SetSysError(fmt.Errorf("生成用户Token失败: %s", err.Error()))
		return loginResp
	}

	// 写入token缓存
	err = cache.NewUserTokenCache(l.ctx).SetToken(userID, tokenType, token)
	if err != nil {
		l.SetSysError(fmt.Errorf("写入用户Token失败: %s", err.Error()))
		return loginResp
	}

	// 组装返回数据
	loginResp.Token = token
	loginResp.UserId = userID
	loginResp.IsSubmitProfile = userInfo.IsSubmitProfile
	loginResp.Name = userInfo.Name
	loginResp.IsNew = isNewUser
	loginResp.CreateTime = userInfo.CreateTime

	return loginResp
}

// @Description: 使用put发起http请求把本地文件上传到r2
// @since 2024-09-12 18:44:28
func (l *CTestLogic) UploadLocalFileToR2(ctx context.Context, signUrl string, filePath string) (int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	r, err := http.NewRequest(http.MethodPut, signUrl, file)
	if err != nil {
		return 0, err
	}

	contentType := "application/octet-stream"
	if ext := filepath.Ext(filePath); ext != "" {
		switch ext {
		case ".webp":
			contentType = "image/webp"
		case ".jpg", ".jpeg":
			contentType = "image/jpeg"
		case ".png":
			contentType = "image/png"
		case ".gif":
			contentType = "image/gif"
		}
	}
	r.Header.Set("Content-Type", contentType)

	fileInfo, err := file.Stat()
	if err != nil {
		return 0, err
	}
	r.Header.Set("Content-Length", strconv.FormatInt(fileInfo.Size(), 10))

	client := &http.Client{}
	resp, err := client.Do(r)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, fmt.Errorf("upload failed with status: %s", resp.Status)
	}

	return resp.StatusCode, nil
}
