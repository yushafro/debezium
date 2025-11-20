package logger

import (
	"context"

	"go.uber.org/zap"
)

const (
	dev  = "development"
	prod = "production"
	key  = "logger"

	requestID = "request_id"
	traceID   = "trace_id"

	ErrCtxHasNoLogger = "no logger found in context"
)

type L interface {
	Info(ctx context.Context, msg string, fields ...zap.Field)
	Error(ctx context.Context, msg string, fields ...zap.Field)
	Debug(ctx context.Context, msg string, fields ...zap.Field)
	Fatal(ctx context.Context, msg string, fields ...zap.Field)
	Stop() error
}

type l struct {
	l *zap.Logger
}

func New(env string) L {
	config := zap.NewProductionConfig()
	if env == dev {
		config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	}

	logger, err := config.Build()
	if err != nil {
		return &l{
			l: zap.L(),
		}
	}

	return &l{
		l: logger,
	}
}

func (l *l) Stop() error {
	return l.l.Sync()
}

func (l *l) Info(ctx context.Context, msg string, fields ...zap.Field) {
	fields = addIDs(ctx, fields)

	l.l.Info(msg, fields...)
}

func (l *l) Error(ctx context.Context, msg string, fields ...zap.Field) {
	fields = addIDs(ctx, fields)

	l.l.Error(msg, fields...)
}

func (l *l) Debug(ctx context.Context, msg string, fields ...zap.Field) {
	fields = addIDs(ctx, fields)

	l.l.Debug(msg, fields...)
}

func (l *l) Fatal(ctx context.Context, msg string, fields ...zap.Field) {
	fields = addIDs(ctx, fields)

	l.l.Fatal(msg, fields...)
}

func WithLogger(ctx context.Context, logger L) context.Context {
	return context.WithValue(ctx, key, logger)
}

func FromContext(ctx context.Context) L {
	logger, ok := ctx.Value(key).(L)
	if ok {
		return logger
	}

	return New("dev")
}

func addIDs(ctx context.Context, fields []zap.Field) []zap.Field {
	id, ok := ctx.Value(requestID).(string)
	if ok {
		fields = append(fields, zap.String(requestID, id))
	}

	id, ok = ctx.Value(traceID).(string)
	if ok {
		fields = append(fields, zap.String(traceID, id))
	}

	return fields
}
