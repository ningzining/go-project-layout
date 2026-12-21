package handler

import (
	"alice/internal/pkg/response"
	"alice/internal/pkg/xerr"
	"alice/internal/system/service"
	v1 "alice/pkg/api/system/v1"

	"github.com/gin-gonic/gin"
)

type LoginHandler struct {
	service *service.Service
}

func NewLoginHandler(service *service.Service) *LoginHandler {
	return &LoginHandler{service: service}
}

func (h *LoginHandler) Login(c *gin.Context) {
	var req v1.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	data, err := h.service.Login.Login(&req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, data)
}

func (h *LoginHandler) Register(c *gin.Context) {
	var req v1.RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, xerr.ErrBind.SetMessage(err.Error()))
		return
	}
	if err := h.service.Login.Register(&req); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, nil)
}
