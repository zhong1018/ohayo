package crypter

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"

	"ohayo/pkg/utils"
)

// Md5Hash
// @Description:
// @param s
// @return string
// @since 2022-11-24 11:12:47
func Md5Hash(s string) string {
	p := md5.New()
	p.Write([]byte(s))
	md5Str := hex.EncodeToString(p.Sum(nil))
	return md5Str
}

// Md5To24 返回一个24位md5加密后的字符串
func Md5HashTo24(str string) string {
	return Md5Hash(str)[4:28]
}

// Md5To16 返回一个16位md5加密后的字符串
func Md5HashTo16(str string) string {
	return Md5Hash(str)[8:24]
}

// Md5ToVisId 生成游客Id
func Md5ToVisId(udid string) string {
	jsTime := utils.JsTimeToUnix()
	s := strconv.FormatInt(jsTime, 10)
	subStrToMd5 := Md5Hash(udid + s)[4:24]
	return subStrToMd5
}

func GetMd5String(s string) string {
	h := md5.New()
	h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil))
}

// GenSign 生成签名
func GenSign(data map[string]interface{}, key string) string {
	// 提取键到切片
	keys := make([]string, 0, len(data))
	for key := range data {
		keys = append(keys, key)
	}

	// 对键进行排序
	sort.Strings(keys)

	var result string
	// 输出排序后的键和对应的值
	for _, key := range keys {
		result += fmt.Sprintf("%s=%v&", key, data[key])
	}

	result += "key=" + key
	return GetMd5String(result)
}
