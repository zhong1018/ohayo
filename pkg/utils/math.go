package utils

import (
	"fmt"
	"strconv"
	
	"github.com/shopspring/decimal"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2023/1/16 18:04

// GetShortenNumber
// @Description: 数字转字符串单位
// @param n
// @param precision
// @return string
// @since 2023-01-16 18:58:23
func GetShortenNumber(n int, precision int) string {
	var out string
	if n < 1e+3 {
		out = strconv.Itoa(n)
	} else if n < 1e+6 {
		out = fmt.Sprintf("%vk", decimal.NewFromInt(int64(n)).Div(decimal.NewFromInt(1e+3)).Round(int32(precision)).String())
	} else if n < 1e+9 {
		out = fmt.Sprintf("%vm", decimal.NewFromInt(int64(n)).Div(decimal.NewFromInt(1e+6)).Round(int32(precision)).String())
	} else if n < 1e+12 {
		out = fmt.Sprintf("%vb", decimal.NewFromInt(int64(n)).Div(decimal.NewFromInt(1e+9)).Round(int32(precision)).String())
	} else {
		out = strconv.Itoa(n)
	}
	
	return out
}

// Round64
// @Description: 四舍五入保留小数
// @param f
// @param n
// @return float64
// @since 2023-01-27 21:32:11
func Round64(f float64, n int) float64 {
	floatStr := fmt.Sprintf("%."+strconv.Itoa(n)+"f", f)
	inst, _ := strconv.ParseFloat(floatStr, 64)
	
	return inst
}
