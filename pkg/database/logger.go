package database

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"gopkg.in/natefinch/lumberjack.v2"
)

func NewLumberjackWriter(opt LoggerConfig) io.Writer {
	// 没有目录，则输出到标准输出
	if opt.Dir == "" {
		return os.Stdout
	}
	if opt.MaxSize == 0 {
		opt.MaxSize = 10
	}
	if opt.MaxAge == 0 {
		opt.MaxAge = 30
	}
	if opt.MaxBackups == 0 {
		opt.MaxBackups = 10
	}

	return &lumberjack.Logger{
		Filename:   filepath.Join(opt.Dir, "gorm.log"),
		MaxSize:    opt.MaxSize,
		MaxAge:     opt.MaxAge,
		MaxBackups: opt.MaxBackups,
		LocalTime:  true,
		Compress:   opt.Compress,
	}
}

type Level int

const (
	InfoLevel  Level = 4
	WarnLevel  Level = 3
	ErrorLevel Level = 2
)

// String returns a lower-case ASCII representation of the log level.
func (l Level) String() string {
	switch l {
	case InfoLevel:
		return "info"
	case WarnLevel:
		return "warn"
	case ErrorLevel:
		return "error"
	default:
		return fmt.Sprintf("Level(%d)", l)
	}
}

func GetGormLevel(level string) Level {
	switch level {
	case InfoLevel.String():
		return InfoLevel
	case WarnLevel.String():
		return WarnLevel
	case ErrorLevel.String():
		return ErrorLevel
	default:
		return WarnLevel
	}
}
