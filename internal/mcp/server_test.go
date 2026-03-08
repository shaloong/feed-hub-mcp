package mcpserver

import "testing"

func TestDeref(t *testing.T) {
	if got := deref(nil); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}

	value := "hello"
	if got := deref(&value); got != "hello" {
		t.Fatalf("expected hello, got %q", got)
	}
}
