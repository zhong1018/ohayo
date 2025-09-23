package middleware

import (
	"bytes"
	"io/ioutil"
	"net/http"
	"net/url"
	"runtime/debug"
	"strings"
	"time"

	"ohayo/pkg/wslogger"

	"github.com/gin-gonic/gin"
	jsoniter "github.com/json-iterator/go"
	"github.com/tidwall/gjson"
)

/**
@Description:
@Author: MingQun Zhang
@Date: 2023/5/4
**/

// SysOperationRecord
// @Description:
// @since 2024-05-04 14:52:58
type SysOperationRecord struct {
	Ip      string `json:"ip" form:"ip" `           // 请求ip
	Method  string `json:"method" form:"method" `   // 请求方法
	Path    string `json:"path" form:"path" `       // 请求路径
	Status  int    `json:"status" form:"status" `   // 请求状态
	Latency int64  `json:"latency" form:"latency" ` // 延迟
	Agent   string `json:"agent" form:"agent"`      // 代理
	Trace   string `json:"trace"`
	Body    string `json:"body" form:"body" `       // 请求Body
	Resp    string `json:"resp" form:"resp"`        // 响应Body
	UserID  int    `json:"user_id" form:"user_id" ` // 用户id

}

// LoggerMiddleware
// @Description:
// @return gin.HandlerFunc
// @since 2024-05-04 14:37:02
func LoggerMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var body []byte

		if ctx.Request.Method != http.MethodGet {
			var err error
			body, err = ioutil.ReadAll(ctx.Request.Body)
			if err != nil {
				wslogger.Error("read body from request error:" + err.Error())
			} else {
				ctx.Request.Body = ioutil.NopCloser(bytes.NewBuffer(body))
			}
		} else {
			query := ctx.Request.URL.RawQuery
			query, _ = url.QueryUnescape(query)
			split := strings.Split(query, "&")
			m := make(map[string]string)
			for _, v := range split {
				kv := strings.Split(v, "=")
				if len(kv) == 2 {
					m[kv[0]] = kv[1]
				}
			}
			body, _ = jsoniter.Marshal(&m)
		}

		token := ctx.Request.Header.Get(`token`)
		userId := 0
		if token != `` {
			// jwtSalt := config.String("token_jwt_salt.app", "")
			// userId, _ = service.NewUserService(global.DB).AuthJwtValid(token, jwtSalt)
		}
		record := SysOperationRecord{
			Ip:     ctx.ClientIP(),
			Method: ctx.Request.Method,
			Path:   ctx.Request.URL.Path,
			Agent:  ctx.Request.UserAgent(),
			Body:   string(body),
			UserID: userId,
		}

		writer := responseBodyWriter{
			ResponseWriter: ctx.Writer,
			body:           &bytes.Buffer{},
		}
		ctx.Writer = writer

		now := time.Now()

		ctx.Next()
		record.Latency = time.Since(now).Milliseconds()
		record.Resp = writer.body.String()

		respCode := gjson.Get(record.Resp, `code`).Int()
		if respCode != 0 {
			debug.PrintStack()
			// ffmt.D(record.Trace)
		}
	}

}

type responseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (r responseBodyWriter) Write(b []byte) (int, error) {
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}
