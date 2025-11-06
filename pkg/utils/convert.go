package utils

import (
	"net/url"
	"strconv"
	"strings"
)

func EncodeURIComponent(str string) string {
	r := url.QueryEscape(str)
	r = strings.Replace(r, "+", "%20", -1)
	return r
}

/**
 * string转换int
 * @method parseInt
 * @param  {[type]} b string        [description]
 * @return {[type]}   [description]
 */
func ParseInt(b string, defInt int) int {
	id, err := strconv.Atoi(b)
	if err != nil {
		return defInt
	} else {
		return id
	}
}

/**
 * int转换string
 * @method parseInt
 * @param  {[type]} b string        [description]
 * @return {[type]}   [description]
 */
func ParseString(b int) string {
	id := strconv.Itoa(b)
	return id
}

/**
 * int64转换string
 * @method parseInt
 * @param  {[type]} b string        [description]
 * @return {[type]}   [description]
 */
func ParseStringInt64(b int64) string {
	id := strconv.FormatInt(b, 10)
	return id
}

func ParseInt64String(b string) int64 {
	id, _ := strconv.ParseInt(b, 10, 64)
	return id
}

// ParseFloatToString 转换浮点数为string
// @method func
// @param  {[type]} t *             Tools [description]
// @return {[type]}   [description]
func ParseFloatToString(f float64, pre int) string {
	return strconv.FormatFloat(f, 'f', pre, 64)
}

// ParseStringFloat64
// @Description:
// @param s
// @return float64
func ParseStringFloat64(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

func InterfaceToInt(inter interface{}) int {
	switch inter.(type) {
	case string:
		str := inter.(string)
		res, _ := strconv.Atoi(str)
		return res
	case int:
		return inter.(int)
	case float64:
		return int(inter.(float64))
	}
	
	return 0
}
