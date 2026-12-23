package router

import (
	"alice/internal/pkg/middleware"
	"alice/internal/pkg/response"
	"alice/internal/pkg/xerr"
	"alice/internal/system/service"

	_ "alice/api/docs"

	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func RegisterHandler(engine *gin.Engine, appService *service.Service, authn gin.HandlerFunc, auther middleware.Auther) {
	// 注册基础路由
	registerBaseHandler(engine)
	// 注册业务路由
	registerBizHandler(engine, appService, authn, auther)
}

func registerBaseHandler(g *gin.Engine) {
	// 注册 404 路由
	g.NoRoute(func(c *gin.Context) { response.Error(c, xerr.ErrPageNotFound) })
	// 注册 /ping 路由
	g.GET("/ping", func(c *gin.Context) { response.OK(c, gin.H{"msg": "pong"}) })
	// 注册 pprof 路由
	pprof.Register(g)
	// 仅调试模式开放 Swagger 文档页
	if gin.Mode() == gin.DebugMode {
		g.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}
}

func registerBizHandler(g *gin.Engine, appService *service.Service, authn gin.HandlerFunc, auther middleware.Auther) {
	v1 := g.Group("/api/v1")
	{
		registerAuthRouter(v1, appService)
		registerUserRouter(v1, appService, authn, auther)
	}
}
