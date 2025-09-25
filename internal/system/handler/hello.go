package handler

import (
	"apiserver/internal/system/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func HelloHandler(ctx *service.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "hello",
		})
	}
}
