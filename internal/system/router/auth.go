package router

import (
	"alice/internal/system/handler"
	"alice/internal/system/service"

	"github.com/gin-gonic/gin"
)

func registerAuthRouter(g *gin.RouterGroup, svc *service.Service) {
	authHandler := handler.NewAuthHandler(svc)
	g.POST("/login", authHandler.Login)
	g.POST("/register", authHandler.Register)
}
