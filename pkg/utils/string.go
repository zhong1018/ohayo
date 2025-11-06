package utils

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/golang-module/carbon/v2"
	jsoniter "github.com/json-iterator/go"
	"github.com/shopspring/decimal"
	"github.com/tidwall/gjson"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2023/1/16 18:25

// FormatDiffTime
// @Description:
// @param beforeTime
// @param afterTime
// @return string
// @since 2023-08-14 19:41:38
func FormatDiffTime(beforeTime, afterTime int) string {
	s := carbon.CreateFromTimestamp(int64(beforeTime)).DiffAbsInSeconds(carbon.CreateFromTimestamp(int64(afterTime)))

	h := s / (60 * 60)

	m := decimal.NewFromInt(s - h*3600).Div(decimal.NewFromInt(60)).Ceil().IntPart()

	if m == 0 {
		return fmt.Sprintf(`%dh`, h)
	}
	if h == 0 {
		return fmt.Sprintf(`%dmin`, m)
	}
	return fmt.Sprintf(`%dh %dmin`, h, m)
}

// Stripslashes
// @Description:
// @param str
// @return string
// @since 2023-07-21 16:02:21
func Stripslashes(str string) string {
	var dstRune []rune
	strRune := []rune(str)
	strLenth := len(strRune)
	for i := 0; i < strLenth; i++ {
		if strRune[i] == []rune{'\\'}[0] {
			i++
		}
		dstRune = append(dstRune, strRune[i])
	}
	return string(dstRune)
}

// StringConcat
// @Description:
// @param args
// @return string
func StringConcat(args ...string) string {
	var buffer bytes.Buffer
	for _, str := range args {
		buffer.WriteString(str)
	}
	return buffer.String()
}

// GetJsonData
// @Description:
// @param data
// @since 2023-06-25 10:56:40
func GetJsonData(data interface{}, path string) (gjson.Result, error) {
	mapData, err := jsoniter.Marshal(data)
	if err != nil {
		return gjson.Result{}, err
	}
	return gjson.Get(string(mapData), path), nil
}

// StrPad
// @Description: 填充字符串的左或右侧
// @param Input 规定要填充的字符串。
// @param PadLength 规定新字符串的长度。如果该值小于原始字符串的长度，则不进行任何操作。
// @param PadString 规定供填充使用的字符串。
// @param PadType 0=填充字符串的左侧。1=填充字符串的右侧。2=填充字符串的两侧。
// @return string
// @since 2023-01-16 18:31:12
func StrPad(Input string, PadLength int, PadString string, PadType int) string {
	var leftPad, rightPad = 0, 0

	numPadChars := PadLength - len(Input)

	if numPadChars <= 0 {
		return Input
	}

	var buffer bytes.Buffer
	buffer.WriteString(Input)

	switch PadType {
	case 0:
		leftPad = numPadChars
		rightPad = 0
	case 1:
		leftPad = 0
		rightPad = numPadChars
	case 2:
		rightPad = numPadChars / 2
		leftPad = numPadChars - rightPad
	}

	var leftBuffer bytes.Buffer

	/* 左填充：循环添加字符*/
	for i := 0; i < leftPad; i++ {
		leftBuffer.WriteString(PadString)
		if leftBuffer.Len() > leftPad {
			leftBuffer.Truncate(leftPad)
			break
		}
	}

	/* 右填充：循环添加字符串*/
	for i := 0; i < rightPad; i++ {
		buffer.WriteString(PadString)
		if buffer.Len() > PadLength {
			buffer.Truncate(PadLength)
			break
		}
	}

	leftBuffer.WriteString(buffer.String())

	return leftBuffer.String()

}

func StrToArrayInt(str string) []int {
	var res []int
	strList := strings.Split(str, ",")
	for _, v := range strList {
		res = append(res, ParseInt(v, 0))
	}

	return res
}

func ArrayIntToStr(list []int) string {
	if len(list) == 0 {
		return ""
	}
	var strList []string
	for _, v := range list {
		strList = append(strList, strconv.Itoa(v))
	}

	return strings.Join(strList, ",")
}

func FilterEmptyString(arr []string) []string {
	newArr := make([]string, 0)
	for _, v := range arr {
		if v != "" {
			newArr = append(newArr, v)
		}
	}
	return newArr
}

func FilterZeroInt(arr []int) []int {
	newArr := make([]int, 0)
	for _, v := range arr {
		if v != 0 {
			newArr = append(newArr, v)
		}
	}
	return newArr
}

func MbStrLen(s string) int {
	return utf8.RuneCountInString(s)
}

func IsNumeric(str string) bool {
	for _, char := range str {
		if !unicode.IsDigit(char) {
			return false
		}
	}
	return true
}

// TruncateString 截断字符串并确保不会截断Unicode字符
func TruncateString(s string, length int) string {
	runes := []rune(s)
	if len(runes) <= length {
		return s
	}
	return string(runes[:length])
}

// 渲染简单的模板 %s, %s, str1 str2 => str1, str2 值为空默认返回模板
func RenderStrTmp(tmp string, tmpData ...string) string {
	if len(tmpData) > 0 {
		args := make([]any, 0, len(tmpData))
		for _, v := range tmpData {
			if v == "" {
				continue
			}
			args = append(args, v)
		}
		if len(args) == 0 {
			return tmp
		}
		return fmt.Sprintf(tmp, args...)
	}

	return tmp
}
