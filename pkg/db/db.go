package db

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/pkg/errors"
	"gopkg.in/natefinch/lumberjack.v2"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"

	"gorm.io/gorm"

	"gorm.io/gorm/logger"
)

const (
	MysqlDriver    = "mysql"
	PostgresDriver = "postgres"
	Sqlite         = "sqlite"
)

type Config struct {
	Driver          string       `json:"driver" yaml:"driver"`                       // 数据库驱动，mysql、postgres
	Dsn             string       `json:"dsn" yaml:"dsn"`                             // 数据库连接字符串
	MaxIdleConns    int          `json:"max_idle_conns" yaml:"max_idle_conns"`       // 最大空闲连接数
	MaxOpenConns    int          `json:"max_open_conns" yaml:"max_open_conns"`       // 最大打开连接数
	ConnMaxLifetime int          `json:"conn_max_lifetime" yaml:"conn_max_lifetime"` // 连接最大生命周期，单位秒s
	Logger          LoggerConfig `json:"logger" yaml:"logger"`                       // 日志配置
}

type LoggerConfig struct {
	Level      string `json:"level" yaml:"level"`             // 日志级别，默认info
	Filename   string `json:"filename" yaml:"filename"`       // 日志文件名，默认db.log
	MaxSize    int    `json:"max_size" yaml:"max_size"`       // 日志文件最大大小（MB），默认10MB
	MaxAge     int    `json:"max_age" yaml:"max_age"`         // 日志文件最大保存天数，默认30天
	MaxBackups int    `json:"max_backups" yaml:"max_backups"` // 日志文件最大保存个数，默认30个
	Compress   bool   `json:"compress" yaml:"compress"`       // 是否压缩日志文件，默认不压缩
}

var (
	opens = map[string]func(string) gorm.Dialector{
		MysqlDriver:    mysql.Open,
		PostgresDriver: postgres.Open,
		Sqlite:         sqlite.Open,
	}
)

func New(cfg Config) (*gorm.DB, error) {
	writer, err := newLumberjackWriter(cfg.Logger)
	if err != nil {
		return nil, fmt.Errorf("lumberjack writer new error: %w", err)
	}
	db, err := gorm.Open(opens[cfg.Driver](cfg.Dsn), &gorm.Config{
		Logger: logger.New(
			log.New(writer, "\r\n", log.LstdFlags),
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
	// 测试数据库连接是否成功
	if err := sqlDB.Ping(); err != nil {
		return nil, errors.Wrap(err, "gorm ping fail")
	}
	return db, nil
}

func newLumberjackWriter(c LoggerConfig) (io.Writer, error) {
	if c.Filename == "" {
		return os.Stdout, nil
	}
	if c.Filename != "" {
		if dir := filepath.Dir(c.Filename); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("mkdir %s error: %w", dir, err)
			}
		}
	}
	if c.MaxSize <= 0 {
		c.MaxSize = 100
	}
	if c.MaxAge <= 0 {
		c.MaxAge = 30
	}
	if c.MaxBackups <= 0 {
		c.MaxBackups = 30
	}
	return &lumberjack.Logger{
		Filename:   c.Filename,
		MaxSize:    c.MaxSize,
		MaxAge:     c.MaxAge,
		MaxBackups: c.MaxBackups,
		LocalTime:  true,
		Compress:   c.Compress,
	}, nil
}

type level string

const (
	InfoLevel  = "info"
	WarnLevel  = "warn"
	ErrorLevel = "error"
)

func gormLevel(level string) logger.LogLevel {
	switch level {
	case InfoLevel:
		return logger.Info
	case WarnLevel:
		return logger.Warn
	case ErrorLevel:
		return logger.Error
	default:
		return logger.Info
	}
}
