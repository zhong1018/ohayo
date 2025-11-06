package utils

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/hashicorp/go-version"
)

const Version130 = "1.3.0"
const Version140 = "1.4.0"
const Version141 = "1.4.1"
const Version160 = "1.6.0"
const Version200 = "2.0.0"
const Version210 = "2.1.0"

// IsLessThanV130
//
//	@Description: 是否小于 1.3.0 版本
//	@param v
//	@return bool
//	@since 2024-09-29 09:59:48
func IsLessThanV130(v string) bool {
	return lessThanVersion(v, Version130)
}

// IsLessThanV140
//
//	@Description: 是否小于 1.4.0 版本
//	@param v
//	@return bool
//	@since 2024-11-05 09:59:48
func IsLessThanV140(v string) bool {
	return lessThanVersion(v, Version140)
}

// IsLessThanV160
// @Description: 是否小于 1.6.0 版本
// @param v
// @return bool
// @since 2024-12-26 14:14:04
func IsLessThanV160(v string) bool {
	return lessThanVersion(v, Version160)
}

// IsLessThanV200
//
//	@Description: 是否小于 2.0.0 版本
//	@param v
//	@return bool
//	@since 2024-10-31 18:03:34
func IsLessThanV200(v string) bool {
	return lessThanVersion(v, Version200)
}

// IsLessThanV210
// @Description: 是否小于 2.1.0 版本
// @param v
// @return bool
// @since 2025-01-07 13:44:45
func IsLessThanV210(v string) bool {
	return lessThanVersion(v, Version210)
}

// StrVersionToInt
// @Description: 将字符串版本号转为int格式 例如:1002003
// @param input
// @return int
// @since 2024-11-05 18:06:54
func StrVersionToInt(input string) int {
	// 拆分字符串
	parts := strings.Split(input, ".")

	// 将每部分转换为 3 位格式
	var formattedParts []string
	for _, part := range parts {
		// 将字符串部分转换为整数
		num, _ := strconv.Atoi(part)
		// 格式化为 3 位，不足补零
		formattedPart := fmt.Sprintf("%03d", num)
		formattedParts = append(formattedParts, formattedPart)
	}

	// 连接各部分
	versionStr := strings.Join(formattedParts, "")

	// 输出结果
	versionInt, _ := strconv.Atoi(versionStr)

	return versionInt
}

// IntVersionToStr
// @Description: 将纯数字版本号转为字符串格式 例如:1.2.3
// @param input
// @return string
// @since 2024-11-05 18:07:05
func IntVersionToStr(input int) string {

	// 将整数格式化为左侧补零到 9 位的字符串
	numStr := fmt.Sprintf("%09d", input)

	// 每 3 位拆分并去掉前导零
	var parts []string
	for i := 0; i < len(numStr); i += 3 {
		part := numStr[i : i+3]
		// 去掉前导零
		part = strings.TrimLeft(part, "0")
		// 如果是空字符串（表示该部分全为零），将其变为 "0"
		if part == "" {
			part = "0"
		}
		parts = append(parts, part)
	}

	return strings.Join(parts, ".")
}

// VersionValidator
// @Description: 校验版本号是否合法
// @param input
// @return bool
// @since 2024-11-05 20:49:20
func VersionValidator(input string) bool {
	matched, err := regexp.MatchString(`^\d{1,3}\.\d{1,3}\.\d{1,3}$`, input)
	if err != nil {
		return false
	}

	return matched
}

// lessThanVersion
// @Description: 当前版本是否小于目标版本
// @param currentVersion
// @param compareVersion
// @return bool
// @since 2024-12-26 14:13:41
func lessThanVersion(currentVersion, compareVersion string) bool {
	v1, err := version.NewVersion(currentVersion)
	if err != nil {
		fmt.Println("version.NewVersion", currentVersion, err)
		return false
	}
	v2, _ := version.NewVersion(compareVersion)

	if v1.LessThan(v2) {
		return true
	}

	return false
}
