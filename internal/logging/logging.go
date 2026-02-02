package logging

import (
	"fmt"
	"os"

	"go.uber.org/zap"
)

// NewLogger builds a zap logger configured by LOG_LEVEL.
func NewLogger() (*zap.Logger, error) {
	cfg := zap.NewProductionConfig()
	if levelStr := os.Getenv("LOG_LEVEL"); levelStr != "" {
		level := zap.NewAtomicLevel()
		if err := level.UnmarshalText([]byte(levelStr)); err != nil {
			return nil, fmt.Errorf("invalid LOG_LEVEL: %w", err)
		}
		cfg.Level = level
	}

	return cfg.Build()
}
