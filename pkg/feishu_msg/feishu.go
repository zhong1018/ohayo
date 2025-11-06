package feishu_msg

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"

	"ohayo/pkg/wslogger"

	"github.com/golang-module/carbon/v2"
	"github.com/gookit/config/v2"
)

// SendMsgSync
// @Description: 发送飞书信息(同步)
// @param msg
// @since 2024-06-24 23:48:27
func SendMsgSync(msg string) {
	newFeiShu(``, ``).sendMsg(msg)
}

// SendMsg
// @Description: 发送飞书信息
func SendMsg(msg string) {
	go newFeiShu(``, ``).sendMsg(msg)
}

// SendPayMsg
// @Description:
// @param msg
// @param url
// @param secret
// @since 2024-05-12 14:36:13
func SendPayMsg(msg string) {
	go newFeiShu(config.String(`feishu.pay_hook_url`), config.String(`feishu.pay_secret`)).sendMsg(msg)
}

type msgStruct struct {
	Timestamp int64  `json:"timestamp"`
	Sign      string `json:"sign"`
	MsgType   string `json:"msg_type"`
	Content   struct {
		Text string `json:"text"`
	} `json:"content"`
}

// FeiShu 飞书对象
type feiShu struct {
	HookUrl string
	Secret  string
}

func newFeiShu(hookUrl string, secret string) *feiShu {
	if hookUrl == `` {
		hookUrl = config.String(`feishu.hook_url`)
	}
	if secret == `` {
		secret = config.String(`feishu.secret`)
	}
	return &feiShu{
		HookUrl: hookUrl,
		Secret:  secret,
	}
}

func (FS *feiShu) genSign() (string, error) {
	timestamp := carbon.Now(carbon.UTC).Timestamp()
	stringToSign := fmt.Sprintf("%v", timestamp) + "\n" + FS.Secret
	var data []byte
	h := hmac.New(sha256.New, []byte(stringToSign))
	_, err := h.Write(data)
	if err != nil {
		return "", err
	}
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))
	return signature, nil
}

func (FS *feiShu) sendMsg(msg string) {
	if FS.HookUrl == `` {
		return
	}

	sign, _ := FS.genSign()
	msgData := msgStruct{
		Timestamp: carbon.Now(carbon.UTC).Timestamp(),
		Sign:      sign,
		MsgType:   "text",
		Content: struct {
			Text string `json:"text"`
		}{
			Text: msg,
		},
	}
	postJsonByte, _ := json.Marshal(msgData)
	req, err := http.NewRequest("POST", FS.HookUrl, bytes.NewBuffer(postJsonByte))
	if err != nil {
		wslogger.Error(`feishu error:` + err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		wslogger.Error(`feishu error:` + err.Error())
		return
	}
	defer func() {
		if err = resp.Body.Close(); err != nil {
			wslogger.Error(`feishu error:` + err.Error())
		}
	}()
	_, err = ioutil.ReadAll(resp.Body)

	if err != nil {
		wslogger.Error(`feishu error:` + err.Error())
		return
	}
}
