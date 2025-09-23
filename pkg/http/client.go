package http

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-resty/resty/v2"
)

const (
	KErrCode  = -1
	UserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"
)

type HttpClient struct {
	Client *resty.Client
}

// NewHttpClient
func NewHttpClient() *HttpClient {
	return &HttpClient{Client: resty.New()}
}

// AddHeader
func (hc *HttpClient) AddHeader(key, value string) *HttpClient {
	hc.Client.SetHeader(key, value)

	return hc
}

// AddMultiHeaders
func (hc *HttpClient) AddMultiHeaders(headers map[string]string) *HttpClient {
	for key, value := range headers {
		hc.Client.SetHeader(key, value)
	}

	return hc
}

// 设置代理
func (hc *HttpClient) SetProxy(proxyURL, proxyUser, proxyPass string) *HttpClient {

	hc.Client.SetProxy(proxyURL)
	if proxyUser != "" && proxyPass != "" {
		hc.Client.SetBasicAuth(proxyUser, proxyPass)
	}

	return hc
}

// 设置超时时间
func (hc *HttpClient) SetTimeout(timeout int) *HttpClient {
	hc.Client.SetTimeout(time.Duration(timeout) * time.Second)

	return hc
}

// 设置忽略TSL证书校验
func (hc *HttpClient) SkipTLSVerify() *HttpClient {
	hc.Client.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})

	return hc
}

// 设置重试次数
func (hc *HttpClient) SetRetryCount(retryCount, retryMaxWaitTime int) *HttpClient {
	hc.Client.SetRetryCount(retryCount).SetRetryMaxWaitTime(time.Duration(retryMaxWaitTime) * time.Second).AddRetryCondition(func(r *resty.Response, err error) bool {
		return r.StatusCode() != http.StatusOK
	})

	return hc
}

// 设置不自动解析响应体
func (hc *HttpClient) SetDoNotParseResponse() *HttpClient {
	hc.Client.SetDoNotParseResponse(true)

	return hc
}

// Get
func (hc *HttpClient) Get(url string, body []byte) (int, http.Header, []byte, string, error) {
	return hc.httpRequest(resty.MethodGet, url, body, true)
}

// Post
func (hc *HttpClient) Post(url string, body []byte) (int, http.Header, []byte, string, error) {
	return hc.httpRequest(resty.MethodPost, url, body, true)
}

// Head
func (hc *HttpClient) Head(url string, body []byte) (int, http.Header, []byte, string, error) {
	return hc.httpRequest(resty.MethodHead, url, body, false)
}

// GetHead
func (hc *HttpClient) GetHead(url string, body []byte) (int, http.Header, []byte, string, error) {
	return hc.SetDoNotParseResponse().httpRequest(resty.MethodGet, url, body, false)
}

// PostHead
func (hc *HttpClient) PostHead(url string, body []byte) (int, http.Header, []byte, string, error) {
	return hc.SetDoNotParseResponse().httpRequest(resty.MethodPost, url, body, false)
}

func (hc *HttpClient) httpRequest(method string, url string, body []byte, needBody bool) (int, http.Header, []byte, string, error) {
	// hc.SetProxy("http://127.0.0.1:7890", "", "")
	req := hc.Client.NewRequest()
	req.Method = method
	req.URL = url
	req.SetBody(body)
	resp, err := req.Send()
	if err != nil {
		return KErrCode, nil, nil, "", err
	}

	if resp.StatusCode() != http.StatusOK {
		return resp.StatusCode(), nil, nil, "", errors.New(fmt.Sprintf("Request failed: HttpCode[%d]", resp.StatusCode()))
	}

	var respBody []byte
	if needBody {
		respBody = resp.Body()
	}

	return resp.StatusCode(), resp.Header(), respBody, resp.RawResponse.Request.URL.String(), nil
}
