package handler

import (
	"alice/internal/pkg/response"
	"alice/internal/pkg/xerr"
	"alice/internal/system/service"
	v1 "alice/pkg/api/system/v1"
	"strconv"

	"github.com/gin-gonic/gin"
)

type userHandler struct {
	service *service.Service
}

func NewUserHandler(service *service.Service) *userHandler {
	return &userHandler{service: service}
}

// Create 创建用户.
//
// @Summary 创建用户
// @Tags User
// @Accept json
// @Produce json
// @Param req body v1.CreateUserReq true "创建参数"
// @Success 200 {object} response.R{data=v1.UserInfo}
// @Failure 400 {object} response.R
// @Router /api/v1/users [post]
func (h *userHandler) Create(c *gin.Context) {
	var req v1.CreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, xerr.ErrBind.SetMessage(err.Error()))
		return
	}
	data, err := h.service.User.Create(&req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, data)
}

// List 用户列表.
//
// @Summary 用户列表
// @Tags User
// @Accept json
// @Produce json
// @Param req query v1.ListUsersReq false "分页参数"
// @Success 200 {object} response.R{data=response.PageData{list=[]v1.UserInfo}}
// @Failure 400 {object} response.R
// @Router /api/v1/users [get]
func (h *userHandler) List(c *gin.Context) {
	var req v1.ListUsersReq
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, xerr.ErrBind.SetMessage(err.Error()))
		return
	}
	data, total, err := h.service.User.List(&req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.PageOK(c, data, total)
}

// Get 用户详情.
//
// @Summary 用户详情
// @Tags User
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} response.R{data=v1.UserInfo}
// @Failure 400 {object} response.R
// @Router /api/v1/users/{id} [get]
func (h *userHandler) Get(c *gin.Context) {
	id, err := parseUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	data, err := h.service.User.Get(id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, data)
}

// Update 更新用户.
//
// @Summary 更新用户
// @Tags User
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Param req body v1.UpdateUserReq true "更新参数"
// @Success 200 {object} response.R{data=v1.UserInfo}
// @Failure 400 {object} response.R
// @Router /api/v1/users/{id} [put]
func (h *userHandler) Update(c *gin.Context) {
	id, err := parseUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	var req v1.UpdateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, xerr.ErrBind.SetMessage(err.Error()))
		return
	}
	data, err := h.service.User.Update(id, &req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, data)
}

// Delete 删除用户.
//
// @Summary 删除用户
// @Tags User
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} response.R
// @Failure 400 {object} response.R
// @Router /api/v1/users/{id} [delete]
func (h *userHandler) Delete(c *gin.Context) {
	id, err := parseUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	if err := h.service.User.Delete(id); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, nil)
}

// UpdateEnabled 启用/禁用用户.
//
// @Summary 启用/禁用用户
// @Tags User
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Param req body v1.UpdateUserEnabledReq true "启用状态"
// @Success 200 {object} response.R
// @Failure 400 {object} response.R
// @Router /api/v1/users/{id}/enabled [put]
func (h *userHandler) UpdateEnabled(c *gin.Context) {
	id, err := parseUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	var req v1.UpdateUserEnabledReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, xerr.ErrBind.SetMessage(err.Error()))
		return
	}
	if err := h.service.User.SetEnabled(id, *req.Enabled); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, nil)
}

func parseUserID(c *gin.Context) (uint, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return 0, xerr.ErrInvalidParameter.SetMessage("invalid user id")
	}
	return uint(id), nil
}
