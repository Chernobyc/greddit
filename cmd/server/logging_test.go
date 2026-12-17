package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTextLogRetainsAndRotatesSecurityHistory(t *testing.T) {
	var stderr bytes.Buffer
	dir := t.TempDir()
	path := filepath.Join(dir, "security.log")
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	logger := newLogger(&stderr, path, 180)
	logger.Info("request", "request_id", "access")
	logger.Info("security_event", "request_id", "first")

	// A replacement process uses the same path and sees the existing file.
	logger = newLogger(&stderr, path, 180)
	logger.Error("request_error", "request_id", "second")
	data, err := root.ReadFile("security.log")
	if err != nil || !strings.Contains(string(data), "request_id=first") ||
		!strings.Contains(string(data), "request_id=second") || strings.Contains(string(data), "access") {
		t.Fatalf("unexpected active text log: %s, error: %v", data, err)
	}
	logger.Info("security_event", "request_id", "third")
	old, err := root.ReadFile("security.log.1")
	if err != nil || !bytes.Equal(data, old) {
		t.Fatalf("unexpected rotated text log: %s, error: %v", old, err)
	}
	current, err := root.ReadFile("security.log")
	if err != nil || !strings.Contains(string(current), "request_id=third") {
		t.Fatalf("unexpected new text log: %s, error: %v", current, err)
	}
	if !strings.Contains(stderr.String(), `"request_id":"first"`) || !strings.Contains(stderr.String(), `"request_id":"access"`) {
		t.Fatal("JSON stream missing records")
	}
}

func TestTextLogFailurePreservesJSON(t *testing.T) {
	var stderr bytes.Buffer
	logger := newLogger(&stderr, filepath.Join(t.TempDir(), "missing", "security.log"), 1024)
	logger.Info("security_event", "request_id", "first")
	logger.Info("security_event", "request_id", "second")
	output := stderr.String()
	if !strings.Contains(output, `"request_id":"first"`) || !strings.Contains(output, `"request_id":"second"`) ||
		strings.Count(output, "security_log_file_unavailable") != 1 || strings.Contains(output, "missing") {
		t.Fatalf("unexpected failure output: %s", output)
	}
}
