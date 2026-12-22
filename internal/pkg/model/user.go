package model

import (
	"alice/pkg/auth"
	"strings"
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model // 嵌入gorm.Model，包含ID、CreatedAt、UpdatedAt、DeletedAt字段

	Phone       string    `json:"phone" gorm:"column:phone;size:11;comment:手机号"`
	Password    string    `json:"password" gorm:"column:password;comment:密码哈希"`
	Username    string    `json:"username" gorm:"column:name;size:32;comment:用户名"`
	Email       string    `json:"email" gorm:"column:email;size:64;comment:邮箱"`
	Enabled     bool      `json:"enabled" gorm:"column:enabled;default:true;comment:是否启用"`
	LastLoginAt time.Time `json:"last_login_at" gorm:"column:last_login_at;comment:最后登录时间"`
}

func (u *User) TableName() string {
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
	if u.Password == "" || strings.HasPrefix(u.Password, "$2") {
		return nil
	}
	hash, err := auth.Encrypt(u.Password)
	if err != nil {
		return err
	}
	u.Password = string(hash)
	return nil
}
