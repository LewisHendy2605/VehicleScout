package logger

import (
	"fmt"
	"io"
	"path/filepath"

	"log/slog"
	"os"

	"gopkg.in/natefinch/lumberjack.v2"
)

func New(name string) (*slog.Logger, error) {
	// Set log level
	logLevel := slog.LevelInfo

	switch os.Getenv("LOG_LEVEL") {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	}

	// Set output options (default: enabled)
	logFile := os.Getenv("LOG_FILE") != "false"
	logConsole := os.Getenv("LOG_CONSOLE") != "false"

	if !logFile && !logConsole {
		return nil, fmt.Errorf("at least one log output must be enabled")
	}

	var writers []io.Writer

	// Configure file logging
	if logFile {
		logDir := os.Getenv("LOG_DIR")

		if logDir == "" {
			logDir = "./logs"
		}

		// Resolve absolute path
		logDir, err := filepath.Abs(filepath.Clean(logDir))
		if err != nil {
			return nil, err
		}

		// Create directory
		if err := os.MkdirAll(logDir, 0755); err != nil {
			return nil, err
		}

		fileLogger := &lumberjack.Logger{
			Filename:   filepath.Join(logDir, fmt.Sprintf("%s.log", name)),
			MaxSize:    10,
			MaxBackups: 5,
			MaxAge:     30,
			Compress:   true,
			LocalTime:  false,
		}

		writers = append(writers, fileLogger)
	}

	// Configure console logging
	if logConsole {
		writers = append(writers, os.Stdout)
	}

	// Combine outputs
	output := io.MultiWriter(writers...)

	// Configure handler
	handler := slog.NewJSONHandler(output, &slog.HandlerOptions{
		Level: logLevel,
	})

	return slog.New(handler), nil
}
