package service

import (
	"alice/internal/system/repo"
	"alice/internal/system/svc"
)

type Service struct {
	Auth *authService
	User *userService
}

func New(ctx *svc.ServiceContext, repo *repo.Repo) *Service {
	return &Service{
		Auth: newAuthService(ctx, repo),
		User: newUserService(ctx, repo),
	}
}
