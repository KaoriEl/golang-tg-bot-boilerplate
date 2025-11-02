package logger

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/KaoriEl/golang-tg-bot-boilerplate/internal/config"
	"go.uber.org/fx"
)

func NewLogger(cfg *config.Config, lc fx.Lifecycle) *slog.Logger {
	var l slog.Level
	switch strings.ToLower(cfg.AppLogLevel) {
	case "debug":
		l = slog.LevelDebug
	case "info":
		l = slog.LevelInfo
	case "warn":
		l = slog.LevelWarn
	case "error":
		l = slog.LevelError
	default:
		l = slog.LevelInfo
	}

	logOpts := slog.HandlerOptions{
		Level:       l,
		AddSource:   true,
		ReplaceAttr: replaceAttr,
	}
	logHandler := slog.NewJSONHandler(os.Stdout, &logOpts)
	logger := slog.New(logHandler).
		With(slog.String("stage", cfg.Env)).
		With(slog.String("service", cfg.AppName))

	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			logger.Info("Logger initialized")

			return nil
		},
		OnStop: func(_ context.Context) error {
			logger.Info("Logger stopped")

			return nil
		},
	})

	return logger
}

func replaceAttr(_ []string, a slog.Attr) slog.Attr {
	switch a.Key {
	case "time":
		return slog.String("timestamp", a.Value.Time().Format(time.RFC3339))
	case "msg":
		return slog.String("rest", a.Value.String())
	case "level":
		return slog.String("severity", a.Value.String())
	default:
		return a
	}
}
