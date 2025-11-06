package utils

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"io/ioutil"
	"math/rand"
	"net/http"
	"net/url"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/dlclark/regexp2"
	"github.com/go-resty/resty/v2"
	jsoniter "github.com/json-iterator/go"
)

// Md5
// @Description:
// @param s
// @return string
// @since 2022-11-24 11:12:47
func Md5(s string) string {
	p := md5.New()
	p.Write([]byte(s))
	md5Str := hex.EncodeToString(p.Sum(nil))
	return md5Str
}

// Md5To24 返回一个24位md5加密后的字符串
func Md5To24(str string) string {
	return Md5(str)[4:28]
}

// Md5To16 返回一个16位md5加密后的字符串
func Md5To16(str string) string {
	return Md5(str)[8:24]
}

// IfCond 三元运算支持简单预算 *禁止复杂的结构与设计背道而驰
func IfCond(condition bool, trueVal, falseVal interface{}) interface{} {
	if condition {
		return trueVal
	}
	return falseVal
}

// RandNumCode
// @Description: 生成随机字符串
// @return string
func RandNumCode(codeLen int) string {

	rawStr := "1234567890"

	buf := make([]byte, 0, codeLen)
	b := bytes.NewBuffer(buf)

	rand.Seed(time.Now().UnixNano())
	for rawStrLen := len(rawStr); codeLen > 0; codeLen-- {
		randNum := rand.Intn(rawStrLen)
		b.WriteByte(rawStr[randNum])
	}
	return b.String()
}

// ReadFile
// @Description:
// @param path
func ReadFile(path string) string {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return ``
	}
	return string(data)
}

// Strval 获取变量的字符串值
// 浮点型 3.0将会转换成字符串3, "3"
// 非数值或字符类型的变量将会被转换成JSON格式字符串
func Strval(value interface{}) string {
	var key string
	if value == nil {
		return key
	}

	switch value.(type) {
	case string:
		key = value.(string)
	case []byte:
		key = string(value.([]byte))
	default:
		newValue, _ := jsoniter.Marshal(value)
		key = string(newValue)
	}

	return key
}

// RandStr
// @Description:
// @param n
// @return string
func RandStr(n int) string {
	result := make([]byte, n/2)
	rand.Read(result)
	return hex.EncodeToString(result)
}

// PasswordCheck
// @Description:
// @param str
// @return bool
// @since 2022-11-30 15:02:31
func PasswordCheck(str string) bool {
	reg, _ := regexp2.Compile(`^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)[a-zA-Z\d~!@#$%^]{6,18}$`, 0)
	m, _ := reg.MatchString(str)
	return m
}

// ErrorStack
// @Description:
// @param err
// @return string
// @since 2023-02-10 17:41:50
func ErrorStack(err error, deep ...int) string {
	deepHeight := 4
	if len(deep) > 0 {
		deepHeight = deep[0]
	}
	if err != nil {
		msg := ``
		for i := 0; i < deepHeight; i++ {
			_, file, line, _ := runtime.Caller(i)
			msg = msg + file + strconv.Itoa(line) + `
`
		}
		msg = msg + err.Error() + `
`
		return msg
	}
	return ``
}

// GetUrlExtMime
// @Description: 获取URL的媒体类型和文件名
// @param rawURL
// @return string
// @since 2024-07-10 16:43:14
func GetUrlExtMime(rawURL string, headerInfo map[string]string, respHeader *http.Header) (string, string, string) {
	// 解析URL
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", "", ""
	}
	// 尝试从路径中获取文件后缀
	name := path.Base(parsedURL.Path)

	var contentType string
	if respHeader != nil {
		contentType = respHeader.Get("Content-type")
	}
	var buffer []byte
	if contentType == "" {
		client := resty.New().SetTimeout(3 * time.Second).SetHeaders(headerInfo)
		headResp, err := client.R().Head(rawURL)
		if err != nil {
			return "", "", name
		}

		// 从Header获取类型
		contentType = headResp.Header().Get("Content-Type")
		if headResp.StatusCode() != http.StatusOK || contentType == "" {
			// 如果HEAD请求未能确定文件类型，通过GET请求获取文件前512字节来检测Content-Type
			getResp, err := client.SetDoNotParseResponse(true).R().Get(rawURL)
			if err != nil || getResp.StatusCode() != http.StatusOK {
				return "", "", name
			}

			contentType = getResp.Header().Get("Content-Type")
			// 读取前512字节
			if contentType == "" {
				buffer = make([]byte, 512)
				_, err = io.ReadFull(getResp.RawBody(), buffer)
				if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
					return "", "", name
				}
				// 检测Content-Type
				contentType = http.DetectContentType(buffer)
			}
		}
	}

	contentType = strings.ToLower(contentType)

	// 获取媒体类型
	var ext string
	if contentType != "" {
		ext = ExtensionByType(contentType)
		if ext != "" {
			ext = ext[1:]
		}
	}

	pathExt := path.Ext(parsedURL.Path)
	// 特殊处理 content-type 不是视频类型，但资源后缀是 .m3u8 的场景
	if !IsVideoFile(ext) && IsM3u8File(pathExt) {
		mineType := TypeByExtension(pathExt)
		if pathExt != "" && mineType != "" {
			ext = pathExt[1:]
			contentType = mineType
		}
	}

	// 文本格式的内容需要在判断下是内容否为 m3u8 格式的内容
	if ext == "txt" {
		if len(buffer) == 0 {
			headerInfo["Range"] = "bytes=0-500"
			client := resty.New().SetTimeout(3 * time.Second).SetHeaders(headerInfo)
			getResp, err := client.SetDoNotParseResponse(true).R().Get(rawURL)
			if err != nil || (getResp.StatusCode() != http.StatusOK && getResp.StatusCode() != http.StatusPartialContent) {
				return "", "", name
			}
			buffer = make([]byte, 50)
			_, _ = io.ReadFull(getResp.RawBody(), buffer)
			delete(headerInfo, "Range")
		}
		if strings.HasPrefix(strings.ToUpper(string(buffer)), "#EXTM3U") {
			ext = "m3u8"
		}
	}

	// header类型为空或者是二进制流
	if ext == "" || contentType == "application/octet-stream" || IsHtmlFile(ExtensionByType(contentType)) {
		mineType := TypeByExtension(pathExt)
		if pathExt != "" && mineType != "" {
			ext = pathExt[1:]
			contentType = mineType
		}
	}

	return ext, contentType, name
}

// GenFileHash
//
//	@Description:
//	@param files
//	@return string
//	@return error
//	@since 2024-07-11 14:16:36
func GenFileHash(files []string) (string, error) {
	if files == nil || len(files) == 0 {
		return "", nil
	}
	if len(files) == 1 {
		cmd := exec.Command("sha256sum", files[0])
		out, err := cmd.Output()
		if err != nil {
			return "", err
		}
		outs := strings.Split(string(out), " ")
		return outs[0], nil
	}

	// 多个文件合并生成 hash
	// 构建 cat 命令，拼接多个文件的内容
	catCmd := exec.Command("cat", files...)
	// 构建 sha256sum 命令
	shaCmd := exec.Command("sha256sum")
	// 获取 cat 命令的输出，并将其作为 sha256sum 的输入
	pipe, err := catCmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("failed to get stdout pipe: %v", err)
	}
	// 将 cat 命令的输出传递给 sha256sum 命令的标准输入
	shaCmd.Stdin = pipe
	// 启动 cat 命令
	if err := catCmd.Start(); err != nil {
		return "", fmt.Errorf("failed to start cat command: %v", err)
	}
	// 执行 sha256sum 命令，并获取其输出
	out, err := shaCmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to run sha256sum command: %v", err)
	}

	// 等待 cat 命令完成
	if err := catCmd.Wait(); err != nil {
		return "", fmt.Errorf("failed to wait for cat command: %v", err)
	}

	outs := strings.Split(string(out), " ")
	return outs[0], nil
}

func ChmodDir(filePath string, perm string) error {
	dir := filepath.Dir(filePath)
	err := exec.Command("chmod", perm, dir).Run()
	if err != nil {
		return err
	}
	return nil
}

const (
	Bytes = 1
	KB    = Bytes * 1024
	MB    = KB * 1024
	GB    = MB * 1024
	TB    = GB * 1024
	PB    = TB * 1024
)

// FormatBytesUseInt 将字节大小转换为B, KB, MB, GB等单位 ( Int 格式 )
func FormatBytesUseInt(size int) string {
	switch {
	case size >= PB:
		return fmt.Sprintf("%dPB", size/PB)
	case size >= TB:
		return fmt.Sprintf("%dTB", size/TB)
	case size >= GB:
		return fmt.Sprintf("%dGB", size/GB)
	case size >= MB:
		return fmt.Sprintf("%dMB", size/MB)
	case size >= KB:
		return fmt.Sprintf("%dKB", size/KB)
	default:
		return fmt.Sprintf("%dB", size)
	}
}

// FormatDefinedMsg 格式化自定义消息
func FormatDefinedMsg(msg string, msgSlice []string) string {
	if len(msgSlice) == 0 {
		return msg
	}

	var args []any
	for _, v := range msgSlice {
		args = append(args, v)
	}
	return fmt.Sprintf(msg, args...)
}

// GetTraceId 获取traceId
func GetTraceId(ctx context.Context) string {
	traceId := ctx.Value("x-trace-id")
	if traceId == nil {
		return "unknown"
	}
	return traceId.(string)
}

// GetCallStack
// @Description: 获取调用栈
// @since 2024-12-20 16:34:46
func GetCallStack() string {
	pc := make([]uintptr, 10) // 预分配最多 10 层栈帧
	n := runtime.Callers(0, pc)

	result := ""
	// 遍历栈帧
	for i := 0; i < n; i++ {
		fn := runtime.FuncForPC(pc[i] - 1) // -1 修正地址偏移
		if fn != nil {
			file, line := fn.FileLine(pc[i] - 1)
			result = fmt.Sprintf("%sFunction: %s\nFile: %s\nLine: %d\n", result, fn.Name(), file, line)
		}
	}
	return result
}
