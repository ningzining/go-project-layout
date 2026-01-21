package db

import (
	"io"
	"os"
	"path/filepath"

	"gopkg.in/natefinch/lumberjack.v2"
	"gorm.io/gorm/logger"
)

func newLumberjackWriter(opt LoggerOptions) io.Writer {
	// 没有目录，则输出到标准输出
	if opt.Dir == "" {
		return os.Stdout
	}
	if opt.FileName == "" {
		opt.FileName = "db.log"
	}
	if opt.MaxSize <= 0 {
		opt.MaxSize = 10
	}
	if opt.MaxAge <= 0 {
		opt.MaxAge = 30
	}
	if opt.MaxBackups <= 0 {
		opt.MaxBackups = 30
	}
	return &lumberjack.Logger{
		Filename:   filepath.Join(opt.Dir, opt.FileName),
		MaxSize:    opt.MaxSize,
		MaxAge:     opt.MaxAge,
		MaxBackups: opt.MaxBackups,
		LocalTime:  true,
		Compress:   opt.Compress,
	}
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
