package model

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model // 嵌入gorm.Model，包含ID、CreatedAt、UpdatedAt、DeletedAt字段

	Phone        string    `json:"phone" gorm:"column:phone;size:11;comment:手机号"`
	PasswordHash string    `json:"password_hash" gorm:"column:password_hash;comment:密码哈希"`
	Username     string    `json:"username" gorm:"column:name;size:32;comment:用户名"`
	Email        string    `json:"email" gorm:"column:email;size:64;comment:邮箱"`
	IsAdmin      bool      `json:"is_admin" gorm:"column:is_admin;default:false;comment:是否为管理员"`
	Enabled      bool      `json:"enabled" gorm:"column:enabled;default:true;comment:是否启用"`
	LastLoginAt  time.Time `json:"last_login_at" gorm:"column:last_login_at;comment:最后登录时间"`
}

func (User) TableName() string {
	return "sys_user"
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	return u.Encrypt()
}

func (u *User) BeforeUpdate(tx *gorm.DB) error {
	return u.Encrypt()
}

// Encrypt 加密
func (u *User) Encrypt() error {
	if u.PasswordHash == "" {
		return nil
	}

	if hash, err := bcrypt.GenerateFromPassword([]byte(u.PasswordHash), bcrypt.DefaultCost); err != nil {
		return err
	} else {
		u.PasswordHash = string(hash)
		return nil
	}
}
