package handler

import (
	"alice/internal/pkg/response"
	"alice/internal/pkg/xerr"
	"alice/internal/system/service"
	v1 "alice/pkg/api/system/v1"

	"github.com/gin-gonic/gin"
)

type authHandler struct {
	service *service.Service
}

func NewAuthHandler(service *service.Service) *authHandler {
	return &authHandler{service: service}
}

// Login 用户登录.
//
// @Summary 用户登录
// @Tags Auth
// @Accept json
// @Produce json
// @Param req body v1.LoginReq true "登录参数"
// @Success 200 {object} response.R{data=v1.LoginInfo}
// @Failure 400 {object} response.R
// @Router /api/v1/login [post]
func (h *authHandler) Login(c *gin.Context) {
	var req v1.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, xerr.ErrBind.SetMessage(err.Error()))
		return
	}
	data, err := h.service.Auth.Login(&req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, data)
}

// Register 用户注册.
//
// @Summary 用户注册
// @Tags Auth
// @Accept json
// @Produce json
// @Param req body v1.RegisterReq true "注册参数"
// @Success 200 {object} response.R
// @Failure 400 {object} response.R
// @Router /api/v1/register [post]
func (h *authHandler) Register(c *gin.Context) {
	var req v1.RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, xerr.ErrBind.SetMessage(err.Error()))
		return
	}
	if err := h.service.Auth.Register(&req); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, nil)
}
