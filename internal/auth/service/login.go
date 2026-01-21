package service

import (
	"alice/internal/auth/service/dto"
	"alice/internal/auth/svc"
)

type LoginService struct {
	ctx *svc.ServiceContext
}

func NewLoginService(ctx *svc.ServiceContext) *LoginService {
	return &LoginService{ctx: ctx}
}

func (s *LoginService) Login(req *dto.LoginReq) (*dto.LoginInfo, error) {
	return nil, nil
}
