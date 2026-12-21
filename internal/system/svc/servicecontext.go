package svc

import (
	"alice/internal/system/config"
)

type ServiceContext struct {
	Config config.Config
}

func MustNewServiceContext(cfg config.Config) *ServiceContext {
	return newServiceContext(cfg)
}

func newServiceContext(cfg config.Config) *ServiceContext {
	return &ServiceContext{
		Config: cfg,
	}
}
