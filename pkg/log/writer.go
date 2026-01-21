package log

import (
	"io"
	"path/filepath"

	"gopkg.in/natefinch/lumberjack.v2"
)

func newLumberjackWriter(opt *Options) io.Writer {
	if opt.Filename == "" {
		opt.Filename = "log.log"
	}
	return &lumberjack.Logger{
		Filename:   filepath.Join(opt.Path, opt.Filename),
		MaxSize:    opt.MaxSize,
		MaxAge:     opt.MaxAge,
		MaxBackups: opt.MaxBackups,
		LocalTime:  true,
		Compress:   opt.Compress,
	}
}
