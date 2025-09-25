package service

import (
	"apiserver/internal/config"
	"apiserver/pkg/database"
	"log"

	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB
}

func MustNewServiceContext(cfg config.Config) *ServiceContext {
	ctx, err := NewServiceContext(cfg)
	if err != nil {
		log.Fatalf("NewServiceContext fail, err: %v", err)
	}
	return ctx
}

func NewServiceContext(cfg config.Config) (*ServiceContext, error) {
	db, err := database.Setup(cfg.Database)
	if err != nil {
		return nil, err
	}

	return &ServiceContext{
		Config: cfg,
		DB:     db,
	}, nil
}
