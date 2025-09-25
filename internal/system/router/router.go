package router

import (
	"apiserver/internal/system/handler"
	"apiserver/internal/system/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine, ctx *service.ServiceContext) {
	registerDefaultRouter(r)
	registerHelloRouter(r, ctx)
}

func registerDefaultRouter(r *gin.Engine) {
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
}

func registerHelloRouter(r *gin.Engine, ctx *service.ServiceContext) {
	r.GET("/hello", handler.HelloHandler(ctx))
}
