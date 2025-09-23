package m3u8

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
)

const userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"

// @Title:
// @Author: MingQun Zhang
// @Date: 2024/7/4 上午9:57

// httpGetWithRetry performs an HTTP GET request with retry logic.
func httpGetWithRetry(urlStr string, retryCount int, reqHeader *map[string]string) (isRedirectReq bool, reqBaseUrl *url.URL, body []byte, err error) {

	client := resty.New()
	client.SetRetryCount(retryCount). // 设置重试次数
						SetTimeout(10 * time.Second).                               // 设置超时时间
						SetRetryWaitTime(1 * time.Second).                          // 每次重试等待时间
						SetRetryMaxWaitTime(5 * time.Second).                       // 设置重试最大等待时间
						AddRetryCondition(func(r *resty.Response, err error) bool { // 追加重试规则
			return err == nil && r.StatusCode() != http.StatusOK
		})

	req := client.NewRequest().SetHeader("User-Agent", userAgent)
	if reqHeader != nil {
		req.SetHeaders(*reqHeader)
	}
	resp, err := req.Get(urlStr)
	if err != nil {
		return isRedirectReq, reqBaseUrl, nil, err
	}

	// 获取响应状态码
	if resp.StatusCode() != http.StatusOK {
		return isRedirectReq, reqBaseUrl, nil, errors.New(fmt.Sprintf("获取URL=%s 内容失败, HTTPCODE[%d], ReqHeader=%+v", urlStr, resp.StatusCode(), req.Header))
	}

	// 判断请求的URL和实际的是否一致 不一致的话代表重定向了, 修改基础URL
	if urlStr != resp.RawResponse.Request.URL.String() {
		isRedirectReq = true
	}

	return isRedirectReq, resp.RawResponse.Request.URL, resp.Body(), err
}

// httpHeadWithRetry performs an HTTP HEAD request with retry logic.
func httpHeadWithRetry(urlStr string, retryCount int, reqHeader *map[string]string) (header http.Header, err error) {
	client := resty.New()

	client.SetRetryCount(retryCount). // 设置重试次数
						SetTimeout(3 * time.Second).                                // 设置超时时间
						SetRetryWaitTime(1 * time.Second).                          // 每次重试等待时间
						SetRetryMaxWaitTime(5 * time.Second).                       // 设置重试最大等待时间
						AddRetryCondition(func(r *resty.Response, err error) bool { // 追加重试规则
			return err == nil && r.StatusCode() != http.StatusOK
		})

	req := client.NewRequest().SetHeader("User-Agent", userAgent)
	if reqHeader != nil {
		req.SetHeaders(*reqHeader)
	}

	resp, err := req.Head(urlStr)
	if err != nil {
		return nil, err
	}

	// 获取响应状态码
	if resp.StatusCode() != http.StatusOK {
		return nil, errors.New(fmt.Sprintf("获取URL=%s 信息失败, HTTPCODE[%d]", urlStr, resp.StatusCode()))
	}

	return resp.Header(), nil
}

// parseDuration parses the duration from the EXTINF line.
func parseDuration(s string) float64 {
	d, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0
	}
	return d
}

// resolveURL
// @Description: 拼接URL地址
// @param uri
// @return string
// @since 2024-07-08 11:34:47
func resolveURL(baseURL *url.URL, uri string) string {
	if uri == "" {
		return ""
	}

	relativeURL, err := url.Parse(uri)
	if err != nil {
		return ""
	}

	relative := baseURL.ResolveReference(relativeURL)

	// 如果原先的URL里有参数，则不再拼接参数
	if len(relative.RawQuery) > 0 {
		return relative.String()
	}

	// 取出待拼接链接参数切片保持顺序
	var relativeQueryKey []string
	querySlice := strings.Split(relative.RawQuery, "&")
	for _, query := range querySlice {
		if query == "" {
			continue
		}

		queryInfo := strings.SplitN(query, "=", 2)
		if len(queryInfo) > 0 {
			key, _ := url.QueryUnescape(queryInfo[0])
			relativeQueryKey = append(relativeQueryKey, key)
		}
	}

	// 取出原始链接切片参数保持顺序
	var baseQueryKey []string
	baseQuerySlice := strings.Split(baseURL.RawQuery, "&")
	for _, query := range baseQuerySlice {
		if query == "" {
			continue
		}

		queryInfo := strings.SplitN(query, "=", 2)
		if len(queryInfo) > 0 {
			// 跳过这个参数 因为vk.com这个网站比较特殊
			if queryInfo[0] == "cmd" && queryInfo[1] == "videoPlayerCdn" {
				continue
			}

			key, _ := url.QueryUnescape(queryInfo[0])
			baseQueryKey = append(baseQueryKey, key)
		}
	}

	// 合并完整请求参数
	relativeParams := relative.Query()
	baseParams := baseURL.Query()
	for _, key := range baseQueryKey {
		value := baseParams.Get(key)
		if relativeParams.Get(key) == "" && value != "" {
			relativeParams.Set(key, value)
			relativeQueryKey = append(relativeQueryKey, key)
		}
	}

	// 按顺序重新组装参数
	var rawQuery []string
	for _, key := range relativeQueryKey {
		rawQuery = append(rawQuery, fmt.Sprintf("%s=%s", url.QueryEscape(key), url.QueryEscape(relativeParams.Get(key))))
	}
	if len(rawQuery) > 0 {
		relative.RawQuery = strings.Join(rawQuery, "&")
	}

	return relative.String()
}

// 生成SHA-256哈希值
func sha256Hash(input string) string {
	hash := sha256.New()
	hash.Write([]byte(input))
	return fmt.Sprintf("%x", hash.Sum(nil))
}
