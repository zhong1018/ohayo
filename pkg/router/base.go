package router

import (
	"github.com/gin-gonic/gin"
)

// Router
// @Description:
type Router struct {
	Router *gin.Engine
}

// 初始化总路由
type Option func(group *gin.RouterGroup)

// IncludeRouter 注册app的路由配置
func (r *Router) IncludeRouter(group string, opts ...Option) {
	// r.Router.Use(middleware.AdminAuth())
	for _, opt := range opts {
		opt(r.Router.Group(group))
	}
}

// GetRouter
// @Description:
// @receiver r
// @return *gin.Engine
func (r *Router) GetRouter() *gin.Engine {
	return r.Router
}
