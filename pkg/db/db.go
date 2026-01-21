package db

import (
	"log"
	"time"

	"github.com/pkg/errors"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	opens = map[string]func(string) gorm.Dialector{
		MysqlDriver:    mysql.Open,
		PostgresDriver: postgres.Open,
	}
)

func New(cfg *Options) (*gorm.DB, error) {
	db, err := gorm.Open(opens[cfg.Driver](cfg.Dsn), &gorm.Config{
		Logger: logger.New(
			log.New(newLumberjackWriter(cfg.Logger), "\r\n", log.LstdFlags),
			logger.Config{
				SlowThreshold:             200 * time.Millisecond,
				LogLevel:                  gormLevel(cfg.Logger.Level),
				IgnoreRecordNotFoundError: false,
				Colorful:                  true,
			},
		),
	})
	if err != nil {
		return nil, errors.Wrap(err, "gorm open fail")
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, errors.Wrap(err, "gorm get db fail")
	}
	// 设置数据库连接池的最大空闲连接数
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	// 设置数据库连接池的最大打开连接数
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	// 设置数据库连接的最大生命周期
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)
	// 设置数据库连接的最大空闲时间
	sqlDB.SetConnMaxIdleTime(time.Duration(cfg.ConnMaxIdleTime) * time.Second)
	// 测试数据库连接是否成功
	if err := sqlDB.Ping(); err != nil {
		return nil, errors.Wrap(err, "gorm ping fail")
	}
	return db, nil
}
