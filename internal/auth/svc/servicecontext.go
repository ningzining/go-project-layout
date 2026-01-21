package svc

import (
	"alice/internal/auth/config"
	"alice/internal/pkg/xerr"
	"alice/pkg/db"
	"alice/pkg/validator"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config    config.Config
	Validator *validator.Validator
	DB        *gorm.DB
}

func MustNewServiceContext(cfg config.Config) *ServiceContext {
	ctx, err := newServiceContext(cfg)
	if err != nil {
		log.Fatalf("NewServiceContext fail, err: %v", err)
	}
	return ctx
}

func newServiceContext(cfg config.Config) (*ServiceContext, error) {
	validator := validator.New()

	db, err := db.New(&cfg.Database)
	if err != nil {
		return nil, err
	}

	return &ServiceContext{
		Config:    cfg,
		Validator: validator,
		DB:        db,
	}, nil
}

func (s *ServiceContext) Validate(c *gin.Context, d interface{}) error {
	err := c.ShouldBind(d)
	if err != nil {
		return xerr.NewErrCode(xerr.RequestBindError)
	}
	if err := s.Validator.Validate(d); err != nil {
		return xerr.NewErrCodeMsg(xerr.RequestParamError, err.Error())
	}
	return nil
}
