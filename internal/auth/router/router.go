package router

import (
	"alice/internal/auth/handler"
	"alice/internal/auth/svc"
	"alice/pkg/rest"
	"net/http"

	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
)

func RegisterHandler(server *rest.Server, ctx *svc.ServiceContext) {
	// 注册基础路由
	registerBaseHandler(server.Engine())
	// 注册业务路由
	registerBizHandler(server.Engine(), ctx)
}

func registerBaseHandler(g *gin.Engine) {
	// 心跳路由，检测服务是否正常
	g.GET("/ping", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"msg": "pong"}) })
	// 注册 pprof 路由
	pprof.Register(g)
}

func registerBizHandler(g *gin.Engine, ctx *svc.ServiceContext) {
	v1 := g.Group("/api/v1")
	{
		loginHandler := handler.NewLoginHandler(ctx)
		{
			v1.POST("/login", loginHandler.Login)
			v1.POST("/register", loginHandler.Register)
		}
	}
}
