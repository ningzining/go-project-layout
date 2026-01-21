package log

import (
	"fmt"
	"sync"

	"go.uber.org/zap"
)

type zapLogger struct {
	opts *Options
	log  *zap.Logger
}

func New(opts *Options) *zapLogger {
	logger := new(zapLogger)
	logger.opts = opts
	logger.log = newLogger(opts)
	return logger
}

var std = New(defaultConfig())
var mu sync.Mutex

func Init(opts *Options) {
	mu.Lock()
	defer mu.Unlock()
	std = New(opts)
}

type Field = zap.Field

func Logger() *zapLogger {
	return std
}

func Debug(msg string, fields ...Field) {
	std.Debug(msg, fields...)
}

func Debugf(msg string, v ...any) {
	std.Debugf(msg, v...)
}

func Info(msg string, fields ...Field) {
	std.Info(msg, fields...)
}

func Infof(msg string, v ...any) {
	std.Infof(msg, v...)
}

func Warn(msg string, fields ...Field) {
	std.Warn(msg, fields...)
}

func Warnf(msg string, v ...any) {
	std.Warnf(msg, v...)
}

func Error(msg string, fields ...Field) {
	std.Error(msg, fields...)
}

func Errorf(msg string, v ...any) {
	std.Errorf(msg, v...)
}

func Fatal(msg string, fields ...Field) {
	std.Fatal(msg, fields...)
}

func Fatalf(msg string, v ...any) {
	std.Fatalf(msg, v...)
}

func With(k, v string) *zapLogger {
	log := std.log.With(zap.String(k, v))
	return &zapLogger{std.opts, log}
}

func Sync() {
	std.Sync()
}

func (l *zapLogger) Debug(msg string, fields ...Field) {
	l.output(msg, fields...)
}

func (l *zapLogger) Debugf(msg string, v ...any) {
	l.output(fmt.Sprintf(msg, v...))
}

func (l *zapLogger) Info(msg string, fields ...Field) {
	l.output(msg, fields...)
}

func (l *zapLogger) Infof(msg string, v ...any) {
	l.output(fmt.Sprintf(msg, v...))
}

func (l *zapLogger) Warn(msg string, fields ...Field) {
	l.output(msg, fields...)
}

func (l *zapLogger) Warnf(msg string, v ...any) {
	l.output(fmt.Sprintf(msg, v...))
}

func (l *zapLogger) Error(msg string, fields ...Field) {
	l.output(msg, fields...)
}

func (l *zapLogger) Errorf(msg string, v ...any) {
	l.output(fmt.Sprintf(msg, v...))
}

func (l *zapLogger) Fatal(msg string, fields ...Field) {
	l.output(msg, fields...)
}

func (l *zapLogger) Fatalf(msg string, v ...any) {
	l.output(fmt.Sprintf(msg, v...))
}

func (l *zapLogger) With(k, v string) *zapLogger {
	log := l.log.With(zap.String(k, v))
	return &zapLogger{std.opts, log}
}

func (l *zapLogger) output(msg string, fields ...Field) {
	l.log.Log(l.opts.Level.ZapLevel(), msg, fields...)
}

func (l *zapLogger) Sync() {
	l.log.Sync()
}
