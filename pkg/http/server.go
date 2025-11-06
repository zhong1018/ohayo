package http

import (
	"net/http"
	"time"

	"ohayo/pkg/feishu_msg"

	"github.com/fvbock/endless"
	"github.com/gin-gonic/gin"
	"gopkg.in/ffmt.v1"
)

// InitServer
// @Description:
// @param address
// @param router
func InitServer(address string, router *gin.Engine) {

	// 平滑重启
	server := endless.NewServer(address, router)
	server.ReadTimeout = 30 * time.Second
	server.WriteTimeout = 30 * time.Second
	server.MaxHeaderBytes = 1 << 20

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		ffmt.D("HTTP服务已退出: " + err.Error())
		feishu_msg.SendMsgSync("HTTP服务已退出: " + err.Error())
	}

	/*
		// 优雅关闭
		server := &http.Server{
			Addr:           address,
			Handler:        router,
			ReadTimeout:    20 * time.Second,
			WriteTimeout:   20 * time.Second,
			MaxHeaderBytes: 1 << 20,
		}
		go func() {
			if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {

			}
		}()

		quit := make(chan os.Signal)
		signal.Notify(quit, os.Interrupt)
		<-quit

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
		}
	*/
}
