package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/koka-news/ohayo-backend/internal/handler"
)

func main() {
	// 1. 创建一个默认的 Gin 引擎
	// gin.Default() 会返回一个包含了 Logger 和 Recovery 中间件的引擎
	r := gin.Default()

	// 2. 注册路由和对应的处理函数
	// 当客户端以 GET 方法请求 /ping 路径时，会调用 handler.Ping 函数
	r.GET("/ping", handler.Ping)

	// 3. 启动 HTTP 服务
	// r.Run() 默认监听并在 0.0.0.0:8080 上启动服务
	log.Println("Server is running on port 8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
