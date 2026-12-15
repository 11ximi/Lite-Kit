package appkit

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
)

// LogOptions configures the structured file+stderr logger.
type LogOptions struct {
	FilePath    string
	Level       slog.Leveler
	MaxBytes    int64 // Rotate when the active log file exceeds MaxBytes (default 5 MiB).
	AlsoStderr  bool
	AddSource   bool
}

// Logger wraps a *slog.Logger and its underlying rotating file handle.
type Logger struct {
	*slog.Logger
	file   *rotatingFile
	path   string
}

// NewLogger creates a structured logger writing to FilePath (with simple
// single-backup rotation) and optionally stderr.
func NewLogger(opts LogOptions) (*Logger, error) {
	if opts.FilePath == "" {
		return nil, fmt.Errorf("appkit: LogOptions.FilePath is required")
	}
	if opts.Level == nil {
		opts.Level = slog.LevelInfo
	}
	if opts.MaxBytes <= 0 {
		opts.MaxBytes = 5 << 20 // 5 MiB
	}
	if err := os.MkdirAll(filepath.Dir(opts.FilePath), 0o755); err != nil {
		return nil, fmt.Errorf("appkit: create log dir: %w", err)
	}

	rf, err := openRotatingFile(opts.FilePath, opts.MaxBytes)
	if err != nil {
		return nil, err
	}

	var w io.Writer = rf
	if opts.AlsoStderr {
		w = io.MultiWriter(os.Stderr, rf)
	}
	handler := slog.NewTextHandler(w, &slog.HandlerOptions{
		Level:     opts.Level,
		AddSource: opts.AddSource,
	})
	return &Logger{
		Logger: slog.New(handler),
		file:   rf,
		path:   opts.FilePath,
	}, nil
}

// FilePath returns the active log file path.
func (l *Logger) FilePath() string {
	return l.path
}

// Close flushes and closes the underlying log file.
func (l *Logger) Close() error {
	if l == nil || l.file == nil {
		return nil
	}
	return l.file.Close()
}

type rotatingFile struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
	size     int64
	f        *os.File
}

func openRotatingFile(path string, maxBytes int64) (*rotatingFile, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("appkit: open log file %s: %w", path, err)
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("appkit: stat log file %s: %w", path, err)
	}
	return &rotatingFile{
		path:     path,
		maxBytes: maxBytes,
		size:     info.Size(),
		f:        f,
	}, nil
}

func (r *rotatingFile) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.size+int64(len(p)) > r.maxBytes && r.size > 0 {
		if err := r.rotateLocked(); err != nil {
			return 0, err
		}
	}
	n, err := r.f.Write(p)
	r.size += int64(n)
	return n, err
}

func (r *rotatingFile) rotateLocked() error {
	if err := r.f.Close(); err != nil {
		return err
	}
	backup := r.path + ".1"
	_ = os.Remove(backup)
	_ = os.Rename(r.path, backup)

	f, err := os.OpenFile(r.path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	r.f = f
	r.size = 0
	return nil
}

func (r *rotatingFile) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.f == nil {
		return nil
	}
	err := r.f.Close()
	r.f = nil
	return err
}
