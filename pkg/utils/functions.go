package utils

import (
	"math"
)

// @Title:
// @Author: MingQun Zhang
// @Date: 2023/2/7 11:53

// GetTotalPageNum
// @Description:
// @param countNum
// @param sizeNum
// @return int
// @since 2023-04-27 16:44:31
func GetTotalPageNum(countNum, sizeNum int) int {
	pageNum := float64(countNum / sizeNum)
	surplusNum := countNum % sizeNum
	if surplusNum != 0 {
		pageNum += 1
	}
	
	return int(math.Floor(pageNum))
}

// GetPageIntervalRange
// @Description:
// @param currentPageNum
// @param countNum
// @param sizeNum
// @return int
// @return int
// @since 2023-04-27 16:44:29
func GetPageIntervalRange(currentPageNum, countNum, sizeNum int) (int, int) {
	begin := currentPageNum * sizeNum
	end := sizeNum + currentPageNum*sizeNum
	if end > countNum {
		end = countNum
	}
	
	return begin, end
}
