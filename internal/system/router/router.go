package router

import (
	"alice/internal/pkg/model"
	"alice/internal/pkg/response"
	"alice/internal/pkg/xerr"
	"alice/internal/system/handler"
	"alice/internal/system/repo"
	"alice/internal/system/service"
	"alice/internal/system/svc"
	"alice/pkg/db"

	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
)

func RegisterHandler(engine *gin.Engine, ctx *svc.ServiceContext) error {
	// 注册基础路由
	registerBaseHandler(engine)
	// 注册业务路由
	return registerBizHandler(engine, ctx)
}

func registerBaseHandler(g *gin.Engine) {
	// 注册 404 路由
	g.NoRoute(func(c *gin.Context) { response.Error(c, xerr.ErrPageNotFound) })
	// 注册 /ping 路由
	g.GET("/ping", func(c *gin.Context) { response.OK(c, gin.H{"msg": "pong"}) })
	// 注册 pprof 路由
	pprof.Register(g)
}

func registerBizHandler(g *gin.Engine, ctx *svc.ServiceContext) error {
	database, err := db.New(ctx.Config.Database)
	if err != nil {
		return err
	}
	if err := database.AutoMigrate(&model.User{}); err != nil {
		return err
	}
	repository := repo.New(database)

	v1 := g.Group("/api/v1")
	{
		loginHandler := handler.NewLoginHandler(service.New(ctx, repository))
		{
			v1.POST("/login", loginHandler.Login)
			v1.POST("/register", loginHandler.Register)
		}
	}
	return nil
}
