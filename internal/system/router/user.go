package router

import (
	"alice/internal/pkg/middleware"
	"alice/internal/system/handler"
	"alice/internal/system/service"

	"github.com/gin-gonic/gin"
)

func registerUserRouter(g *gin.RouterGroup, svc *service.Service, authn gin.HandlerFunc, auther middleware.Auther) {
	userHandler := handler.NewUserHandler(svc)
	users := g.Group("/users", authn, middleware.Authz(auther))
	users.POST("", userHandler.Create)
	users.GET("", userHandler.List)
	users.GET("/:id", userHandler.Get)
	users.PUT("/:id", userHandler.Update)
	users.DELETE("/:id", userHandler.Delete)
	users.PUT("/:id/enabled", userHandler.UpdateEnabled)
}
