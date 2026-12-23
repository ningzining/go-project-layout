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
	"time"

	"gorm.io/gorm"
)

type authService struct {
	ctx  *svc.ServiceContext
	repo *repo.Repo
}

func newAuthService(ctx *svc.ServiceContext, repo *repo.Repo) *authService {
	return &authService{
		ctx:  ctx,
		repo: repo,
	}
}

func (s *authService) Login(req *v1.LoginReq) (*v1.LoginInfo, error) {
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
	token, err := token.Sign(s.ctx.Config.JWT.Key, s.ctx.Config.JWT.Timeout, &token.UserClaims{
		ID:    user.ID,
		Phone: user.Phone,
	})
	if err != nil {
		return nil, xerr.ErrSignToken
	}
	user.LastLoginAt = time.Now()
	if err := s.repo.User.Update(user); err != nil {
		return nil, err
	}
	return &v1.LoginInfo{Token: token}, nil
}

func (s *authService) Register(req *v1.RegisterReq) error {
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
