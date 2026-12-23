package repo

import (
	"alice/internal/pkg/model"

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

// Delete 幂等删除：记录不存在也视为成功
func (u *userRepo) Delete(ID uint) error {
	return u.db.Where("id = ?", ID).Delete(&model.User{}).Error
}

func (u *userRepo) Update(user *model.User) error {
	return u.db.Save(user).Error
}

func (u *userRepo) GetByID(ID uint) (*model.User, error) {
	var user model.User
	if err := u.db.Where("id = ?", ID).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *userRepo) GetByPhone(phone string) (*model.User, error) {
	var user model.User
	if err := u.db.Where("phone = ?", phone).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *userRepo) List(offset, limit int) ([]model.User, int64, error) {
	var total int64
	if err := u.db.Model(&model.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var users []model.User
	if err := u.db.Order("id DESC").Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, 0, err
	}
	return users, total, nil
}
