package service

import (
	"context"
	"errors"

	"ohayo/pkg/wechat"
	"ohayo/pkg/wxmini"
)

// ThirdUserService 第三方用户服务
type ThirdUserService struct {
	BaseService
	wxClient     *wechat.WxClient
	wxIdent      *wechat.IdentUser
	wxMiniClient *wxmini.WxMiniClient
	wxMiniIdent  *wxmini.IdentMiniUser
}

// NewThirdUserService 创建新的第三方用户服务实例
func NewThirdUserService(ctx context.Context) (*ThirdUserService, error) {

	// 初始化微信客户端
	wxClient := wechat.NewWxClient(ctx)
	wxIdent := wxClient.Auth()

	// 初始化微信小程序客户端
	wxMiniClient := wxmini.NewWxMiniClient(ctx)
	wxMiniIdent := wxMiniClient.Auth()

	return &ThirdUserService{
		BaseService:  BaseService{ctx: ctx},
		wxClient:     wxClient,
		wxIdent:      wxIdent,
		wxMiniClient: wxMiniClient,
		wxMiniIdent:  wxMiniIdent,
	}, nil
}

// ThirdUserInfo 第三方用户信息
type ThirdUserInfo struct {
	UserId      string
	DisplayName string
	AvatarUrl   string
	LoginName   string
	Phone       string
}

// GetWxAuthUrl 获取微信授权URL
func (s *ThirdUserService) GetWxAuthUrl(state string) string {
	return s.wxIdent.GenerateOAuthURL(state)
}

// IssetWxToken 微信颁布Token
func (s *ThirdUserService) IssetWxToken(code string) (*wechat.TokenResponse, error) {
	// 颁布token
	userToken, err := s.wxIdent.GetAccessToken(code)
	if err != nil {
		return nil, err
	}

	return userToken, nil
}

// GetWxUserByToken 通过token获取微信用户
func (s *ThirdUserService) GetWxUserByToken(token, openId string) (*ThirdUserInfo, error) {
	// 获取用户信息
	userInfo, err := s.wxIdent.GetUserInfo(token, openId)
	if err != nil {
		return nil, err
	}

	return &ThirdUserInfo{
		UserId:      userInfo.OpenID,
		DisplayName: userInfo.Nickname,
		AvatarUrl:   userInfo.HeadImgURL,
		LoginName:   userInfo.Nickname,
	}, nil
}

// Code2SessionMini 微信小程序登录凭证校验
func (s *ThirdUserService) Code2SessionMini(code string) (*wxmini.Code2SessionResponse, error) {
	if code == "" {
		return nil, errors.New("code is required")
	}

	// 通过code获取session信息
	sessionResp, err := s.wxMiniIdent.Code2Session(code)
	if err != nil {
		return nil, err
	}

	return sessionResp, nil
}

// GetMiniUserByOpenID 通过OpenID获取微信小程序用户
func (s *ThirdUserService) GetMiniUserByOpenID(openID string) (*ThirdUserInfo, error) {
	if openID == "" {
		return nil, errors.New("openID is required")
	}

	// 获取用户信息
	userInfo, err := s.wxMiniIdent.GetUserInfoByOpenID(openID)
	if err != nil {
		return nil, err
	}

	return &ThirdUserInfo{
		UserId:      userInfo.OpenID,
		DisplayName: userInfo.Nickname,
		AvatarUrl:   userInfo.AvatarURL,
		LoginName:   userInfo.Nickname,
	}, nil
}
