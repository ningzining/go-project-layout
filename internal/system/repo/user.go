package repo

import (
	"alice/internal/pkg/model"
	"errors"

	"gorm.io/gorm"
)

type userRepo struct {
	db *gorm.DB
}

func newUserRepo(db *gorm.DB) *userRepo {
	return &userRepo{db: db}
}

func (u *userRepo) Create(user *model.User) error {
	return u.db.Create(&user).Error
}

func (u *userRepo) Delete(ID string) error {
	err := u.db.Where("id = ?", ID).Delete(&model.User{}).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return nil
}

func (u *userRepo) Update(user *model.User) error {
	return u.db.Save(&user).Error
}

func (u *userRepo) GetByPhone(phone string) (*model.User, error) {
	var user model.User
	if err := u.db.Where("phone = ?", phone).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
