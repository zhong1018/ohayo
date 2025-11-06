package utils

import (
	"fmt"
	"strconv"
	"strings"
)

// 生成用户UUID
func UserID2UUID(userId int) (userUUID string) {

	userIdStr := strconv.Itoa(userId)
	idLen := len(userIdStr)
	repeatCount := 32 - idLen
	// 补0到32位长度
	uuidStr := fmt.Sprintf("%[1]s%[2]s", userIdStr, strings.Repeat("0", repeatCount))

	idLenStr := strconv.Itoa(idLen)
	if idLen < 10 {
		idLenStr = "0" + idLenStr
	}
	uuidStr = uuidStr[:30] + idLenStr

	// 拼接为UUID格式
	userUUID = strings.Join([]string{uuidStr[:8], uuidStr[8:12], uuidStr[12:16], uuidStr[16:20], uuidStr[20:]}, "-")

	return userUUID
}

// 把用户UUID转为用户ID
func UserUUID2ID(userUUID string) (userId int) {

	if userUUID == "" {
		return 0
	}

	if strings.Contains(userUUID, "-") == false {
		userId, _ = strconv.Atoi(userUUID)
	} else {
		idLen, err := strconv.Atoi(userUUID[34:])
		if err != nil {
			return 0
		}

		userId, err = strconv.Atoi(strings.ReplaceAll(userUUID, "-", "")[:idLen])
		if err != nil {
			return 0
		}
	}

	return userId
}
