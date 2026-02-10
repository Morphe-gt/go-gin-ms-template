package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var log *zap.Logger

func Init(env string) *zap.Logger {
	if log != nil {
		return log
	}

	var cfg zap.Config

	if env == "production" {
		cfg = zap.NewProductionConfig()
	} else {
		cfg = zap.NewDevelopmentConfig()
		cfg.EncoderConfig.TimeKey = "timestamp"
		cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	}

	cfg.OutputPaths = []string{"stdout"}
	cfg.ErrorOutputPaths = []string{"stderr"}

	logger, _ := cfg.Build()
	log = logger

	return log
}

func L() *zap.Logger {
	if log == nil {
		// fallback logger to avoid panic
		log, _ = zap.NewDevelopment()
	}
	return log
}

func Sync() {
	if log != nil {
		_ = log.Sync()
	}
}
