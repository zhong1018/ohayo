package utils

import (
	"regexp"
	"strconv"
)

// CheckWheelProbability 检测抽奖概率格式
func CheckWheelProbability(probability float64) bool {
	// 编译正则表达式
	re := regexp.MustCompile(`^[01](\.\d{0,4})?$`)

	// 将概率转换为字符串
	probStr := strconv.FormatFloat(probability, 'f', -1, 64)

	// 使用正则表达式检查概率是否合法
	return re.MatchString(probStr)
}
