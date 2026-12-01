package gorm

import (
	"context"
	"log/slog"
	"time"

	"gorm.io/gorm/logger"
)

var levels = map[string]logger.LogLevel{
	"silent": logger.Silent,
	"error":  logger.Error,
	"warn":   logger.Warn,
	"info":   logger.Info,
}

type slogAdapter struct {
	log   *slog.Logger
	level logger.LogLevel
}

func (l slogAdapter) LogMode(level logger.LogLevel) logger.Interface {
	l.level = level
	return l
}

func (l slogAdapter) Info(ctx context.Context, _ string, _ ...any) {
	if l.level >= logger.Info {
		l.log.InfoContext(ctx, "GORM notice")
	}
}

func (l slogAdapter) Warn(ctx context.Context, _ string, _ ...any) {
	if l.level >= logger.Warn {
		l.log.WarnContext(ctx, "GORM warning")
	}
}

func (l slogAdapter) Error(ctx context.Context, _ string, _ ...any) {
	if l.level >= logger.Error {
		l.log.ErrorContext(ctx, "GORM error")
	}
}

func (l slogAdapter) Trace(ctx context.Context, start time.Time, _ func() (string, int64), err error) {
	elapsed := time.Since(start)
	switch {
	case err != nil && l.level >= logger.Error:
		l.log.ErrorContext(ctx, "GORM statement failed", "elapsed", elapsed)
	case l.level >= logger.Info:
		l.log.InfoContext(ctx, "GORM statement completed", "elapsed", elapsed)
	}
}
