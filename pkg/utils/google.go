package utils

import "strings"

// GetGoogleOriginOrderId 获取 google pay 父订阅id
func GetGoogleOriginOrderId(orderId string) string {
	tradeNoS := strings.Split(orderId, "..")
	return tradeNoS[0]
}
