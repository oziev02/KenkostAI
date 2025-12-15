package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ZapLogger реализация логгера на основе zap
type ZapLogger struct {
	logger *zap.Logger
}

// NewZapLogger создает новый zap логгер
func NewZapLogger(level string) (*ZapLogger, error) {
	var zapLevel zapcore.Level
	switch level {
	case "debug":
		zapLevel = zapcore.DebugLevel
	case "info":
		zapLevel = zapcore.InfoLevel
	case "warn":
		zapLevel = zapcore.WarnLevel
	case "error":
		zapLevel = zapcore.ErrorLevel
	default:
		zapLevel = zapcore.InfoLevel
	}

	config := zap.NewProductionConfig()
	config.Level = zap.NewAtomicLevelAt(zapLevel)
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	logger, err := config.Build()
	if err != nil {
		return nil, err
	}

	return &ZapLogger{logger: logger}, nil
}

// Debug логирует debug сообщение
func (l *ZapLogger) Debug(msg string, fields ...interface{}) {
	l.logger.Debug(msg, l.fieldsToZap(fields)...)
}

// Info логирует info сообщение
func (l *ZapLogger) Info(msg string, fields ...interface{}) {
	l.logger.Info(msg, l.fieldsToZap(fields)...)
}

// Warn логирует warn сообщение
func (l *ZapLogger) Warn(msg string, fields ...interface{}) {
	l.logger.Warn(msg, l.fieldsToZap(fields)...)
}

// Error логирует error сообщение
func (l *ZapLogger) Error(msg string, fields ...interface{}) {
	l.logger.Error(msg, l.fieldsToZap(fields)...)
}

// Fatal логирует fatal сообщение и завершает программу
func (l *ZapLogger) Fatal(msg string, fields ...interface{}) {
	l.logger.Fatal(msg, l.fieldsToZap(fields)...)
}

// fieldsToZap конвертирует поля в zap поля
func (l *ZapLogger) fieldsToZap(fields []interface{}) []zap.Field {
	zapFields := make([]zap.Field, 0, len(fields)/2)
	for i := 0; i < len(fields)-1; i += 2 {
		key, ok := fields[i].(string)
		if !ok {
			continue
		}
		zapFields = append(zapFields, zap.Any(key, fields[i+1]))
	}
	return zapFields
}

