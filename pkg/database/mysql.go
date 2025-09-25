package database

import (
	"fmt"
	"log"
	"time"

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

func Setup(cfg Config) (*gorm.DB, error) {
	client, err := gorm.Open(opens[cfg.Driver](cfg.Dsn), &gorm.Config{
		Logger: logger.New(
			log.New(NewLumberjackWriter(cfg.Logger), "\r\n", log.LstdFlags),
			logger.Config{
				SlowThreshold:             time.Second,
				LogLevel:                  logger.LogLevel(GetGormLevel(cfg.Logger.Level)),
				IgnoreRecordNotFoundError: false,
				Colorful:                  true,
			},
		),
	})
	if err != nil {
		return nil, err
	}
	db, err := client.DB()
	if err != nil {
		return nil, err
	}
	// 设置数据库连接池的最大空闲连接数
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	// 设置数据库连接池的最大打开连接数
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	// 设置数据库连接的最大生命周期
	db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)
	// 设置数据库连接的最大空闲时间
	db.SetConnMaxIdleTime(time.Duration(cfg.ConnMaxIdleTime) * time.Second)
	// 测试数据库连接是否成功
	if err := db.Ping(); err != nil {
		return nil, err
	}
	fmt.Printf("database connect success, driver: %s, dsn: %s\n", cfg.Driver, cfg.Dsn)

	return client, nil
}
