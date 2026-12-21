package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/natefinch/lumberjack.v2"
)

type Level string

const (
	DebugLevel string = "debug"
	InfoLevel  string = "info"
	WarnLevel  string = "warn"
	ErrorLevel string = "error"
)

type Config struct {
	Level      Level  `json:"level" yaml:"level"`             // 日志级别
	Filename   string `json:"filename" yaml:"filename"`       // 保存的文件名
	MaxSize    int    `json:"max_size" yaml:"max_size"`       // 单个日志文件最大容量，MB
	MaxBackups int    `json:"max_backups" yaml:"max_backups"` // 保留旧日志文件数量
	MaxAge     int    `json:"max_age" yaml:"max_age"`         // 旧日志文件最大保留天数
	Compress   bool   `json:"compress" yaml:"compress"`       // 是否压缩
}

func validate(c Config) error {
	switch strings.ToLower(string(c.Level)) {
	case DebugLevel, InfoLevel, WarnLevel, ErrorLevel:
	default:
		return fmt.Errorf("invalid level: %s", c.Level)
	}
	if c.MaxSize <= 0 {
		return fmt.Errorf("maxSize must be positive: %v", c.MaxSize)
	}
	if c.MaxAge <= 0 {
		return fmt.Errorf("maxAge must be positive: %v", c.MaxAge)
	}
	if c.MaxBackups <= 0 {
		return fmt.Errorf("maxBackups must be positive: %v", c.MaxBackups)
	}
	return nil
}

func parseLevel(level Level) (slog.Level, error) {
	switch strings.ToLower(string(level)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	}
	return 0, fmt.Errorf("failed to parse level %v", level)
}

func Setup(c Config) error {
	if err := validate(c); err != nil {
		return fmt.Errorf("validate config error: %w", err)
	}
	level, err := parseLevel(c.Level)
	if err != nil {
		return fmt.Errorf("parse level error: %w", err)
	}

	var out io.Writer
	if c.Filename == "" {
		out = os.Stdout
	} else {
		out = &lumberjack.Logger{
			Filename:   c.Filename,
			MaxSize:    c.MaxSize,
			MaxBackups: c.MaxBackups,
			MaxAge:     c.MaxAge,
			Compress:   c.Compress,
		}
		if dir := filepath.Dir(c.Filename); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return fmt.Errorf("mkdir %s error: %w", dir, err)
			}
		}
	}
	handler := slog.NewJSONHandler(out, &slog.HandlerOptions{Level: level, AddSource: true})
	slog.SetDefault(slog.New(handler))
	slog.Info("logger initialized",
		"filename", c.Filename,
		"level", c.Level,
	)
	return nil
}
