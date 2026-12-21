package service

import (
	"alice/internal/pkg/model"
	"alice/internal/pkg/xerr"
	"alice/internal/system/repo"
	"alice/internal/system/svc"
	v1 "alice/pkg/api/system/v1"
	"alice/pkg/auth"
	"alice/pkg/token"
	"errors"

	"gorm.io/gorm"
)

type loginService struct {
	ctx  *svc.ServiceContext
	repo *repo.Repo
}

func newLoginService(ctx *svc.ServiceContext, repo *repo.Repo) *loginService {
	return &loginService{
		ctx:  ctx,
		repo: repo,
	}
}

func (s *loginService) Login(req *v1.LoginReq) (*v1.LoginInfo, error) {
	user, err := s.repo.User.GetByPhone(req.Phone)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, xerr.ErrUserNotExist
		}
		return nil, err
	}
	if err := auth.Compare(user.Password, req.Password); err != nil {
		return nil, xerr.ErrPassword
	}
	if !user.Enabled {
		return nil, xerr.ErrUserAlreadyDisabled
	}
	toekn, err := token.Sign(s.ctx.Config.JWT.Key, s.ctx.Config.JWT.Timeout, &token.UserClaims{
		ID:    user.ID,
		Phone: user.Phone,
	})
	if err != nil {
		return nil, xerr.ErrSignToken
	}
	return &v1.LoginInfo{Token: toekn}, nil
}

func (s *loginService) Register(req *v1.RegisterReq) error {
	_, err := s.repo.User.GetByPhone(req.Phone)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if err == nil {
		return xerr.ErrUserAlreadyExist
	}
	user := &model.User{
		Phone:    req.Phone,
		Password: req.Password,
		Username: req.Username,
		Email:    req.Email,
		Enabled:  true,
	}
	if err := s.repo.User.Create(user); err != nil {
		return err
	}
	return nil
}
