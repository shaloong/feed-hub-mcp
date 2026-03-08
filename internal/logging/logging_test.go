package logging

import "testing"

func TestNewLoggerInvalidLevel(t *testing.T) {
	t.Setenv("LOG_LEVEL", "invalid-level")
	if _, err := NewLogger(); err == nil {
		t.Fatal("expected error for invalid LOG_LEVEL")
	}
}

func TestNewLoggerDefault(t *testing.T) {
	t.Setenv("LOG_LEVEL", "")
	logger, err := NewLogger()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if logger == nil {
		t.Fatal("expected logger instance")
	}
}
