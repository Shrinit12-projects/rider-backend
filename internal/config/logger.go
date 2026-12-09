package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Config struct {
	Environment string
	Level       string
}

type Logger struct {
	*zap.Logger
}

func New(cfg Config) (*Logger, error) {
	var zapConfig zap.Config

	switch cfg.Environment {
	case "development":
		zapConfig = zap.NewDevelopmentConfig()

	case "prod":
		zapConfig = zap.NewProductionConfig()
	default:
		zapConfig = zap.NewDevelopmentConfig()
	}

	level, err := zapcore.ParseLevel(cfg.Level)
	if err != nil {
		return nil, err
	}
	zapConfig.Level = zap.NewAtomicLevelAt(level)

	//Build the logger
	baselogger, err:= zapConfig.Build()

	if err != nil {
		return nil, err
	}

	return &Logger{
		Logger: baselogger,
	},nil
}
