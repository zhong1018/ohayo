package traduora

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-resty/resty/v2"
)

// Client Traduora API 客户端
type Client struct {
	baseURL      string
	projectID    string
	clientID     string
	clientSecret string
	username     string
	password     string
	accessToken  string
	tokenExpiry  time.Time
	httpClient   *resty.Client
}

// Config Traduora 配置
type Config struct {
	BaseURL      string `json:"base_url"`
	ProjectID    string `json:"project_id"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	Username     string `json:"username"`
	Password     string `json:"password"`
}

// AuthResponse 认证响应
type AuthResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   string `json:"expires_in"` // 注意：Traduora 返回的是字符串格式 "86400s"
	TokenType   string `json:"token_type"`
}

// ExportFormat 导出格式
type ExportFormat string

const (
	FormatYAMLNested ExportFormat = "yamlnested"
	FormatYAMLFlat   ExportFormat = "yamlflat"
	FormatJSON       ExportFormat = "json"
	FormatJSONNested ExportFormat = "jsonnested"
)

// NewClient 创建新的 Traduora 客户端
func NewClient(config Config) *Client {
	return &Client{
		baseURL:      config.BaseURL,
		projectID:    config.ProjectID,
		clientID:     config.ClientID,
		clientSecret: config.ClientSecret,
		username:     config.Username,
		password:     config.Password,
		httpClient:   resty.New().SetTimeout(30 * time.Second),
	}
}

// authenticate 认证并获取 access token
func (c *Client) authenticate() error {
	// 如果 token 未过期，直接返回
	if c.accessToken != "" && time.Now().Before(c.tokenExpiry) {
		return nil
	}

	authURL := fmt.Sprintf("%s/api/v1/auth/token", c.baseURL)

	authData := map[string]string{
		"grant_type":    "password",
		"username":      c.username,
		"password":      c.password,
		"client_id":     c.clientID,
		"client_secret": c.clientSecret,
	}

	resp, err := c.httpClient.R().
		SetHeader("Content-Type", "application/json").
		SetBody(authData).
		Post(authURL)

	if err != nil {
		return fmt.Errorf("认证请求失败: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf("认证失败，状态码: %d, 响应: %s", resp.StatusCode(), string(resp.Body()))
	}

	var authResp AuthResponse
	if err := json.Unmarshal(resp.Body(), &authResp); err != nil {
		return fmt.Errorf("解析认证响应失败: %w", err)
	}

	c.accessToken = authResp.AccessToken

	// 解析过期时间（格式为 "86400s"）
	expiresIn, err := parseExpiration(authResp.ExpiresIn)
	if err != nil {
		return fmt.Errorf("解析过期时间失败: %w", err)
	}
	c.tokenExpiry = time.Now().Add(expiresIn)

	return nil
}

// parseExpiration 解析过期时间字符串（如 "86400s"）
func parseExpiration(expiresIn string) (time.Duration, error) {
	if expiresIn == "" {
		return 0, fmt.Errorf("过期时间为空")
	}

	// 如果以 's' 结尾，去掉 's' 并解析为秒
	if len(expiresIn) > 1 && expiresIn[len(expiresIn)-1] == 's' {
		expiresIn = expiresIn[:len(expiresIn)-1]
	}

	// 尝试作为时间字符串解析（如 "1h", "30m"）
	duration, err := time.ParseDuration(expiresIn + "s")
	if err != nil {
		return 0, fmt.Errorf("无法解析过期时间 %s: %w", expiresIn, err)
	}

	return duration, nil
}

// GetLocales 获取项目支持的所有语言
func (c *Client) GetLocales() ([]Locale, error) {
	if err := c.authenticate(); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/api/v1/projects/%s/translations", c.baseURL, c.projectID)

	resp, err := c.httpClient.R().
		SetHeader("Authorization", fmt.Sprintf("Bearer %s", c.accessToken)).
		Get(url)

	if err != nil {
		return nil, fmt.Errorf("获取语言列表失败: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("获取语言列表失败，状态码: %d, 响应: %s", resp.StatusCode(), string(resp.Body()))
	}

	var result struct {
		Data []Locale `json:"data"`
	}

	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("解析语言列表失败: %w", err)
	}

	return result.Data, nil
}

// Export 导出指定语言的翻译
func (c *Client) Export(locale string, format ExportFormat) ([]byte, error) {
	if err := c.authenticate(); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/api/v1/projects/%s/exports?format=%s&locale=%s",
		c.baseURL, c.projectID, format, locale)

	resp, err := c.httpClient.R().
		SetHeader("Authorization", fmt.Sprintf("Bearer %s", c.accessToken)).
		Get(url)

	if err != nil {
		return nil, fmt.Errorf("导出翻译失败 [%s]: %w", locale, err)
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("导出翻译失败 [%s]，状态码: %d, 响应: %s", locale, resp.StatusCode(), string(resp.Body()))
	}

	return resp.Body(), nil
}

// Import 导入翻译文件
func (c *Client) Import(locale string, fileContent []byte, format ExportFormat, fileName string) error {
	if err := c.authenticate(); err != nil {
		return err
	}

	url := fmt.Sprintf("%s/api/v1/projects/%s/imports?locale=%s&format=%s",
		c.baseURL, c.projectID, locale, format)

	resp, err := c.httpClient.R().
		SetHeader("Authorization", fmt.Sprintf("Bearer %s", c.accessToken)).
		SetFileReader("file", fileName, bytes.NewReader(fileContent)).
		Post(url)

	if err != nil {
		return fmt.Errorf("导入翻译失败 [%s]: %w", locale, err)
	}

	if resp.StatusCode() != http.StatusOK && resp.StatusCode() != http.StatusCreated && resp.StatusCode() != http.StatusNoContent {
		return fmt.Errorf("导入翻译失败 [%s]，状态码: %d, 响应: %s", locale, resp.StatusCode(), string(resp.Body()))
	}

	return nil
}

// Locale 语言信息
type Locale struct {
	Code string `json:"code"`
	Name string `json:"name"`
}
