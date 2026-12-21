package repo

import "gorm.io/gorm"

type Repo struct {
	User *userRepo
}

func New(db *gorm.DB) *Repo {
	return &Repo{
		User: newUserRepo(db),
	}
}
