package log

import (
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func newLogger(opt *Options) *zap.Logger {
	return zap.New(
		zapcore.NewTee(
			zapcore.NewCore(
				buildEncoder(opt),
				buildWriteSyncer(opt),
				buildLevelEnabler(opt.Level),
			),
		),
		zap.AddCaller(),
		zap.AddCallerSkip(3),
	)
}

func buildEncoder(opt *Options) zapcore.Encoder {
	switch opt.Format {
	case "json":
		return zapcore.NewJSONEncoder(buildZapProductionConfig())
	default:
		return zapcore.NewConsoleEncoder(buildZapProductionConfig())
	}
}

func buildWriteSyncer(opt *Options) zapcore.WriteSyncer {
	if opt.Path == "" {
		return os.Stdout
	}
	return zapcore.AddSync(newLumberjackWriter(opt))
}

func buildZapProductionConfig() zapcore.EncoderConfig {
	return zapcore.EncoderConfig{
		TimeKey:       "ts",
		LevelKey:      "level",
		NameKey:       "logger",
		CallerKey:     "caller",
		FunctionKey:   zapcore.OmitKey,
		MessageKey:    "msg",
		StacktraceKey: "stacktrace",
		LineEnding:    zapcore.DefaultLineEnding,
		EncodeLevel:   zapcore.LowercaseLevelEncoder,
		EncodeTime: func(ts time.Time, encoder zapcore.PrimitiveArrayEncoder) {
			encoder.AppendString(ts.Format("2006-01-02 15:04:05.000"))
		},
		EncodeDuration: func(d time.Duration, enc zapcore.PrimitiveArrayEncoder) {
			enc.AppendFloat64(float64(d) / float64(time.Millisecond))
		},
		EncodeCaller: zapcore.ShortCallerEncoder,
	}
}

func buildLevelEnabler(lvl Level) zap.LevelEnablerFunc {
	return func(level zapcore.Level) bool {
		return level >= zapcore.Level(lvl.ZapLevel())
	}
}
