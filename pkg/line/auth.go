package line

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-resty/resty/v2"
)

const issetURL = "https://api.line.me/oauth2/v2.1/token"
const verifyURL = "https://api.line.me/oauth2/v2.1/verify"
const profileURL = "https://api.line.me/v2/profile"

type IdentUser struct {
	ctx  context.Context
	conf *Config
}

type UserProfile struct {
	UserId        string `json:"userId"`
	DisplayName   string `json:"displayName"`
	PictureUrl    string `json:"pictureUrl"`
	StatusMessage string `json:"statusMessage"`
}

type IssetToken struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	IdToken      string `json:"id_token"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
	TokenType    string `json:"token_type"`
}

type VerifyToken struct {
	Scope     string `json:"scope"`
	ClientId  string `json:"client_id"`
	ExpiresIn int    `json:"expires_in"`
}

func (l *LineClient) Auth() *IdentUser {
	ident := &IdentUser{
		ctx:  l.Context(),
		conf: l.GetConfig(),
	}

	return ident
}

// IssetToken
// @Description: 颁布Token
// @receiver l
// @param code
// @param redirectUri
// @return *VerifyToken
// @return error
// @since 2025-05-08 14:32:45
func (l *IdentUser) IssetToken(code, redirectUri string) (*IssetToken, error) {

	reqFormData := map[string]string{
		"grant_type":    "authorization_code",
		"code":          code,
		"redirect_uri":  redirectUri,
		"client_id":     l.conf.ClientId,
		"client_secret": l.conf.ClientSecret,
	}

	client := resty.New().SetRetryCount(3).SetRetryWaitTime(time.Second * time.Duration(2)).AddRetryAfterErrorCondition()
	resp, err := client.R().SetContext(l.ctx).
		SetHeader("Content-Type", "application/x-www-form-urlencoded").
		SetResult(&IssetToken{}).
		SetFormData(reqFormData).
		Post(issetURL)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("IssetToken请求失败，状态码:%d,返回内容%s", resp.StatusCode(), string(resp.Body()))
	}

	token := resp.Result().(*IssetToken)

	return token, nil
}

// VerifyToken
// @Description: 校验token
// @receiver l
// @param qtoken
// @return error
// @since 2025-04-17 19:15:07
func (l *IdentUser) VerifyToken(qtoken string) (*VerifyToken, error) {

	client := resty.New().SetRetryCount(3).SetRetryWaitTime(time.Second * time.Duration(2)).AddRetryAfterErrorCondition()
	resp, err := client.R().SetContext(l.ctx).SetResult(&VerifyToken{}).SetQueryParam("access_token", qtoken).Get(verifyURL)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("VerifyToken请求失败，状态码:%d,返回内容%s", resp.StatusCode(), string(resp.Body()))
	}

	token := resp.Result().(*VerifyToken)

	return token, nil
}

// UserInfo
// @Description: 获取line用户信息 api文档  https://developers.line.biz/en/reference/line-login-v2/#get-user-profile
// @receiver l
// @param qtoken
// @return *UserProfile
// @return error
// @since 2025-04-17 19:14:41
func (l *IdentUser) UserInfo(qtoken string) (*UserProfile, error) {

	client := resty.New().SetRetryCount(3).SetRetryWaitTime(time.Second * time.Duration(2)).AddRetryAfterErrorCondition()
	resp, err := client.R().SetContext(l.ctx).SetResult(&UserProfile{}).SetAuthToken(qtoken).Get(profileURL)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("UserInfo请求失败状态码:%d,返回内容%s", resp.StatusCode(), string(resp.Body()))
	}

	user := resp.Result().(*UserProfile)

	return user, nil
}
