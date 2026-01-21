package log

import "go.uber.org/zap/zapcore"

type Options struct {
	Level      Level  // 日志级别
	Path       string // 日志文件路径
	Filename   string // 日志文件名
	Format     string // 日志格式
	MaxSize    int    // 日志文件最大大小（MB）
	MaxAge     int    // 日志文件最大保存天数
	MaxBackups int    // 日志文件最大保存个数
	Compress   bool   // 是否压缩日志文件
}

type Level string

const (
	DebugLevel Level = "debug"
	InfoLevel  Level = "info"
	WarnLevel  Level = "warn"
	ErrorLevel Level = "error"
	FatalLevel Level = "fatal"
)

func (l Level) ZapLevel() zapcore.Level {
	switch l {
	case DebugLevel:
		return zapcore.DebugLevel
	case InfoLevel:
		return zapcore.InfoLevel
	case WarnLevel:
		return zapcore.WarnLevel
	case ErrorLevel:
		return zapcore.ErrorLevel
	case FatalLevel:
		return zapcore.FatalLevel
	default:
		return zapcore.InfoLevel
	}
}

func defaultConfig() *Options {
	return &Options{
		Level:      InfoLevel,
		Path:       "",
		Filename:   "",
		Format:     "",
		MaxSize:    5,
		MaxAge:     30,
		MaxBackups: 30,
		Compress:   false,
	}
}
