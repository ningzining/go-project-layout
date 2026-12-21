package service

import (
	"alice/internal/system/repo"
	"alice/internal/system/svc"
)

type Service struct {
	Login *loginService
}

func New(ctx *svc.ServiceContext, repo *repo.Repo) *Service {
	return &Service{
		Login: newLoginService(ctx, repo),
	}
}
