package ctest

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	cache "ohayo/internal/cache/common"
	commonLogic "ohayo/internal/logic/mapp/common"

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

	userInfo, _, isSysErr, err := userAuthService.CTestLogin(loginArgs)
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

	return loginResp
}

// @Description: 使用put发起http请求把本地文件上传到r2
// @since 2024-09-12 18:44:28
// @Description: 处理文件上传请求并上传到R2
// @since 2024-09-12 18:44:28
func (l *CTestLogic) UploadFileToR2(file multipart.File, fileExt string, uploadScene int) (string, error) {
	contentType := "application/octet-stream"
	switch fileExt {
	case "webp":
		contentType = "image/webp"
	case "jpg", "jpeg":
		contentType = "image/jpeg"
	case "png":
		contentType = "image/png"
	case "gif":
		contentType = "image/gif"
	default:
		return "", fmt.Errorf("unsupported file extension: %s", fileExt)
	}

	// 读取文件内容
	fileData, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}
	commonReq := request.UploadPresignedUrlRequest{
		UploadScene: uploadScene,
		FileExt:     fileExt,
	}
	comLogic := commonLogic.NewCommonLogic(l.ctx, l.db)
	commonResp := comLogic.UploadPresignedUrl(commonReq)
	if comLogic.HasError() {
		return "", comLogic.Error
	}

	signUrl := commonResp.PreSignedUrl
	// 创建请求
	r, err := http.NewRequest(http.MethodPut, signUrl, bytes.NewReader(fileData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// 设置内容类型
	r.Header.Set("Content-Type", contentType)
	r.Header.Set("Access-Control-Allow-Origin", "*")
	// 明确设置Content-Length，防止411错误
	r.ContentLength = int64(len(fileData))

	// 发送请求
	client := &http.Client{}
	resp, err := client.Do(r)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		// 读取错误响应内容以便调试
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("upload failed with status: %s, response: %s", resp.Status, string(respBody))
	}

	return commonResp.EndpointUrl, nil
}

// SignUpAfterPay
// @Description: 报名活动(支付完成)
// @since 2024-09-12 18:44:28
func (l *CTestLogic) SignUpAfterPay(activityId int, userId int) error {
	ctestService := service.NewActivityService(l.ctx, l.db)
	err := ctestService.SignUpAfterPay(activityId, userId)
	if err != nil {
		l.AddError(err)
		return err
	}
	return nil
}
