package logger

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"effective-test/cmd/api/config"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type contextKey string

const (
	requestIDKey contextKey = "request_id"
	loggerKey    contextKey = "logger"
	noRequestID  string     = "no-request-id"
)

//nolint:gochecknoglobals // A process-wide logger keeps request logging simple for this service.
var globalLogger *zap.Logger

func NewRequestID() string {
	return uuid.New().String()
}

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

func WithLogger(ctx context.Context, log *zap.Logger) context.Context {
	return context.WithValue(ctx, loggerKey, log)
}

func GetRequestID(ctx context.Context) string {
	if ctx == nil {
		return noRequestID
	}

	if requestID, ok := ctx.Value(requestIDKey).(string); ok && requestID != "" {
		return requestID
	}

	return noRequestID
}

func Init(core zapcore.Core, options ...zap.Option) {
	globalLogger = zap.New(core, options...)
}

func TestInit() {
	globalLogger = zap.NewNop()
}

func Debug(ctx context.Context, msg string, fields ...zap.Field) {
	getLoggerWithContext(ctx).Debug(msg, fields...)
}

func Info(ctx context.Context, msg string, fields ...zap.Field) {
	getLoggerWithContext(ctx).Info(msg, fields...)
}

func Warn(ctx context.Context, msg string, fields ...zap.Field) {
	getLoggerWithContext(ctx).Warn(msg, fields...)
}

func Error(ctx context.Context, err error, fields ...zap.Field) {
	getLoggerWithContext(ctx).Error(err.Error(), fields...)
}

func Errors(ctx context.Context, errList []error, fields ...zap.Field) {
	errFromSlice := errors.Join(errList...)
	if errFromSlice != nil {
		getLoggerWithContext(ctx).Error(errFromSlice.Error(), fields...)
	}
}

func Fatal(ctx context.Context, err error, fields ...zap.Field) {
	getLoggerWithContext(ctx).Fatal(err.Error(), fields...)
}

func GlobalLogger() *zap.Logger {
	if globalLogger == nil {
		globalLogger = zap.NewNop()
	}

	return globalLogger
}

func InitLogger(loggerConfig config.LoggerConfig) error {
	var level zapcore.Level
	if err := level.Set(loggerConfig.LogLevel); err != nil {
		return fmt.Errorf("failed to init logger: %w", err)
	}

	atomicLevel := zap.NewAtomicLevelAt(level)
	stdout := zapcore.AddSync(os.Stdout)

	var consoleEncoder zapcore.Encoder
	if loggerConfig.Environment == "prod" {
		prodEncoderConfig := zap.NewProductionEncoderConfig()
		prodEncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		consoleEncoder = zapcore.NewJSONEncoder(prodEncoderConfig)
	} else {
		devEncoderConfig := zap.NewDevelopmentEncoderConfig()
		devEncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		devEncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		consoleEncoder = zapcore.NewConsoleEncoder(devEncoderConfig)
	}

	core := zapcore.NewCore(consoleEncoder, stdout, atomicLevel)
	if loggerConfig.Environment == "prod" {
		core = zapcore.NewSamplerWithOptions(core, time.Second, 1000, 1000)
		Init(core, zap.AddStacktrace(zapcore.ErrorLevel))
		return nil
	}

	Init(core, zap.AddCaller(), zap.AddCallerSkip(1), zap.AddStacktrace(zapcore.ErrorLevel))
	return nil
}

func getLoggerWithContext(ctx context.Context) *zap.Logger {
	if ctx == nil {
		return GlobalLogger().With(zap.String("request_id", noRequestID))
	}

	if log, ok := ctx.Value(loggerKey).(*zap.Logger); ok && log != nil {
		return log
	}

	requestID := GetRequestID(ctx)
	return GlobalLogger().With(zap.String("request_id", requestID))
}
