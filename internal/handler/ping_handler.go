package handler

import (
	"net/http" // 引入 net/http 包，用于获取 HTTP 状态码常量

	"github.com/gin-gonic/gin"
)

// Ping 是一个处理 /ping 请求的函数
// Gin 的 Handler 函数固定接收一个 *gin.Context 类型的参数
func Ping(c *gin.Context) {
	// gin.H 是 map[string]interface{} 的一个快捷方式
	// c.JSON() 会将结构体或 map 序列化成 JSON 格式并返回
	// http.StatusOK 是 200 状态码
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
	})
}