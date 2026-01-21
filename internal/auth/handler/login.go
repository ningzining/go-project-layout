package handler

import (
	"alice/internal/auth/service/dto"
	"alice/internal/auth/svc"

	"github.com/bytedance/go-tagexpr/v2/validator"
	"github.com/gin-gonic/gin"
)

type LoginHandler struct {
	ctx *svc.ServiceContext
}

func NewLoginHandler(ctx *svc.ServiceContext) *LoginHandler {
	return &LoginHandler{ctx: ctx}
}

func (h *LoginHandler) Login(c *gin.Context) {
	var req dto.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if err := validator.Validate(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

}

func (h *LoginHandler) Register(c *gin.Context) {

}
