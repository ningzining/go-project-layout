package service

import (
	"alice/internal/pkg/model"
	"alice/internal/pkg/xerr"
	"alice/internal/system/repo"
	"alice/internal/system/svc"
	v1 "alice/pkg/api/system/v1"
	"errors"

	"gorm.io/gorm"
)

type userService struct {
	ctx  *svc.ServiceContext
	repo *repo.Repo
}

func newUserService(ctx *svc.ServiceContext, repo *repo.Repo) *userService {
	return &userService{
		ctx:  ctx,
		repo: repo,
	}
}

func (s *userService) Create(req *v1.CreateUserReq) (*v1.UserInfo, error) {
	_, err := s.repo.User.GetByPhone(req.Phone)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err == nil {
		return nil, xerr.ErrUserAlreadyExist
	}
	user := &model.User{
		Phone:    req.Phone,
		Password: req.Password,
		Username: req.Username,
		Email:    req.Email,
		Enabled:  true,
	}
	if err := s.repo.User.Create(user); err != nil {
		return nil, err
	}
	return toUserInfo(user), nil
}

func (s *userService) Get(id uint) (*v1.UserInfo, error) {
	user, err := s.getModel(id)
	if err != nil {
		return nil, err
	}
	return toUserInfo(user), nil
}

func (s *userService) List(req *v1.ListUsersReq) ([]v1.UserInfo, int64, error) {
	pageIndex := req.GetPageIndex()
	pageSize := req.GetPageSize()
	users, total, err := s.repo.User.List((pageIndex-1)*pageSize, pageSize)
	if err != nil {
		return nil, 0, err
	}
	list := make([]v1.UserInfo, 0, len(users))
	for i := range users {
		list = append(list, *toUserInfo(&users[i]))
	}
	return list, total, nil
}

func (s *userService) Update(id uint, req *v1.UpdateUserReq) (*v1.UserInfo, error) {
	user, err := s.getModel(id)
	if err != nil {
		return nil, err
	}
	if req.Phone != user.Phone {
		existing, err := s.repo.User.GetByPhone(req.Phone)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		if err == nil && existing.ID != user.ID {
			return nil, xerr.ErrUserAlreadyExist
		}
	}
	user.Username = req.Username
	user.Email = req.Email
	user.Phone = req.Phone
	user.Password = req.Password
	if err := s.repo.User.Update(user); err != nil {
		return nil, err
	}
	return toUserInfo(user), nil
}

func (s *userService) Delete(id uint) error {
	return s.repo.User.Delete(id)
}

func (s *userService) SetEnabled(id uint, enabled bool) error {
	user, err := s.getModel(id)
	if err != nil {
		return err
	}
	if user.Enabled == enabled {
		return nil
	}
	user.Enabled = enabled
	return s.repo.User.Update(user)
}

func (s *userService) getModel(id uint) (*model.User, error) {
	user, err := s.repo.User.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, xerr.ErrUserNotExist
		}
		return nil, err
	}
	return user, nil
}

func toUserInfo(user *model.User) *v1.UserInfo {
	return &v1.UserInfo{
		ID:          user.ID,
		Username:    user.Username,
		Email:       user.Email,
		Phone:       user.Phone,
		Enabled:     user.Enabled,
		LastLoginAt: user.LastLoginAt,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}
}
