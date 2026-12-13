package logger

import (
	"fmt"

	"log/slog"
	"os"

	"gopkg.in/natefinch/lumberjack.v2"
)

func New(name string) (*slog.Logger, error) {
	if err := os.MkdirAll("logs", 0755); err != nil {
		return nil, err
	}

	fileLogger := &lumberjack.Logger{
		Filename:   fmt.Sprintf("logs/%s.log", name),
		MaxSize:    10,   // Rotate at 10 MB
		MaxBackups: 5,    // Keep 5 old log files
		MaxAge:     30,   // Delete logs older than 30 days
		Compress:   true, // Compress rotated files
		LocalTime:  false,
	}

	// output := io.MultiWriter(os.Stdout, fileLogger)

	handler := slog.NewJSONHandler(fileLogger, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})

	return slog.New(handler), nil
}
