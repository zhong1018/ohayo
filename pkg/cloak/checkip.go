package cloak

import (
	"encoding/json"
	"errors"
	"net/url"

	"ohayo/pkg/http"
)

type Client struct {
	url string
	key string
}

func NewCloakClient(url string, key string) *Client {
	return &Client{
		url: url,
		key: key,
	}
}

type CheckIPResp struct {
	Sign int             `json:"sign"` // 请求代码 1请求成功   1000 ip地址为空   1001 key值失效(用户不存在)  0系统忙请求异常
	D    CheckIPDataResp `json:"d"`
}

type CheckIPDataResp struct {
	Msg       string `json:"msg"`
	Pam       string `json:"pam"` // 参数里的附加参数
	Reson     string `json:"reson"`
	CheckType int    `json:"check_type"` // 0检测超时异常【可根据业务来判断此时是否需要过滤】  1ip通过  2ip被拦截
}

func (c *Client) CheckIP(formIp string) (int, error) {
	httpClient := http.NewHttpClient().AddMultiHeaders(map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	})
	// 创建 URL 编码的表单数据
	formData := url.Values{}
	formData.Set("real_ip", formIp)
	formData.Set("key", c.key)
	data := []byte(formData.Encode())
	statusCode, _, body, _, err := httpClient.SetTimeout(5).Post(c.url, data)
	if err != nil {
		return 0, err
	}

	res := &CheckIPResp{}
	if statusCode >= 200 && statusCode <= 299 {
		err = json.Unmarshal(body, &res)
		if err != nil {
			return 0, err
		}
		return res.D.CheckType, nil
	}

	return 0, errors.New("check ip fail")
}
