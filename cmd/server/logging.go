package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"sync"
)

const textLogLimit = 10 * 1024 * 1024

func newLogger(stderr io.Writer, textPath string, limit int64) *slog.Logger {
	json := slog.NewJSONHandler(stderr, nil)
	if textPath == "" {
		return slog.New(json)
	}
	file := &rotatingLog{path: textPath, limit: limit, diagnostics: slog.New(json)}
	text := historyHandler{slog.NewTextHandler(file, nil)}
	return slog.New(slog.NewMultiHandler(json, text))
}

type historyHandler struct{ slog.Handler }

func (h historyHandler) Handle(ctx context.Context, record slog.Record) error {
	switch record.Message {
	case "security_event", "request_error":
		return h.Handler.Handle(ctx, record)
	default:
		return nil
	}
}

func (h historyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return historyHandler{h.Handler.WithAttrs(attrs)}
}

func (h historyHandler) WithGroup(name string) slog.Handler {
	return historyHandler{h.Handler.WithGroup(name)}
}

type rotatingLog struct {
	mu          sync.Mutex
	path        string
	limit       int64
	diagnostics *slog.Logger
	failed      bool
}

func (l *rotatingLog) Write(record []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n, err := l.append(record)
	if err != nil && !l.failed {
		l.diagnostics.Warn("security_log_file_unavailable")
	}
	l.failed = err != nil
	return n, err
}

func (l *rotatingLog) append(record []byte) (int, error) {
	length := int64(len(record))
	if length > l.limit {
		return 0, errors.New("log record exceeds file limit")
	}
	info, err := os.Lstat(l.path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}
	if err == nil {
		if !info.Mode().IsRegular() || info.Mode().Perm()&0o077 != 0 {
			return 0, errors.New("log file is not a private regular file")
		}
		if info.Size() > l.limit-length {
			if err := os.Rename(l.path, l.path+".1"); err != nil {
				return 0, err
			}
		}
	}
	file, err := os.OpenFile(l.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return 0, err
	}
	n, err := file.Write(record)
	return n, errors.Join(err, file.Close())
}
