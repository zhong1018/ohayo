package utils

import (
	"math/rand"
	"strings"
)

var digitToChars = map[rune][]rune{
	'0': {'0', 'a', 'e', 'd', 'E', 'K', 'R', 'Q'},
	'1': {'1', 'f', 'g', 'h', 'I', 'S'},
	'2': {'2', 'b', 'c', 'l', 'D', 'H'},
	'3': {'3', 'm', 'n', 'o', 'P', 'J'},
	'4': {'4', 's', 't', 'u', 'W', 'V'},
	'5': {'5', 'x', 'y', 'z', 'A', 'B'},
	'6': {'6', 'p', 'q', 'r', 'F', 'G'},
	'7': {'7', 'j', 'k', 'w', 'M', 'O'},
	'8': {'8', 'v', 'X', 'Y', 'Z', 'U'},
	'9': {'9', 'i', 'C', 'N', 'L', 'T'},
}

// NumberToHash 对数字字串进行编码
func NumberToHash(number string) string {
	var result strings.Builder

	for _, digit := range number {
		// 获取数字对应的字符集合
		if chars, exists := digitToChars[digit]; exists {
			// 随机选择一个字符加入结果
			randomChar := chars[rand.Intn(len(chars))]
			result.WriteRune(randomChar)
		} else {
			// 如果字符不在映射表中，直接跳过或处理异常
			continue
		}
	}

	return result.String()
}

// 定义去掉混淆字符的字符集
const charSet = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ123456789"

// GenerateRandCode 生成随机码
func GenerateRandCode(length int) string {
	code := make([]byte, length)
	for i := 0; i < length; i++ {
		code[i] = charSet[rand.Intn(len(charSet))] // 从字符集中随机选取字符
	}

	return string(code)
}
