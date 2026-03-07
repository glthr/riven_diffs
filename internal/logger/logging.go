package logger

import (
	"fmt"
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	baseLogger *zap.Logger
	sugar      *zap.SugaredLogger
)

// Setup initializes a zap logger that writes to ./logs/<process>.log.
// If a logger is already initialized (e.g. when called from within a pipeline),
// it returns the existing logger with a no-op cleanup to avoid closing a shared file.
func Setup(processName string) (*zap.SugaredLogger, func(), error) {
	if sugar != nil {
		return sugar, func() {}, nil
	}

	if processName == "" {
		processName = "process"
	}

	logDir := "logs"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	logPath := filepath.Join(logDir, fmt.Sprintf("%s.log", processName))
	file, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open log file: %w", err)
	}

	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		MessageKey:     "msg",
		CallerKey:      "caller",
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeDuration: zapcore.StringDurationEncoder,
	}
	encoder := zapcore.NewConsoleEncoder(encoderConfig)
	core := zapcore.NewCore(encoder, zapcore.AddSync(file), zapcore.DebugLevel)

	baseLogger = zap.New(core, zap.AddCaller())
	sugar = baseLogger.Sugar()

	cleanup := func() {
		_ = baseLogger.Sync()
		_ = file.Close()
	}

	return sugar, cleanup, nil
}

// S returns the configured SugaredLogger (or a no-op logger if not configured).
func S() *zap.SugaredLogger {
	if sugar == nil {
		return zap.NewNop().Sugar()
	}
	return sugar
}
