package appkit

import (
	"fmt"
	"log/slog"
)

// BootstrapOptions configures the standard startup foundation for a Lite-*
// desktop application.
type BootstrapOptions[T any] struct {
	AppID           string
	BaseDir         string // Optional portable/test root directory; uses OS user dirs when empty.
	ConfigName      string // Defaults to "settings.json".
	Defaults        func() T
	LogLevel        slog.Leveler
	AlsoStderr      bool
	SingleInstance  bool // When true, acquires an OS lock and returns ErrAlreadyRunning on second launch.
}

// Runtime owns the initialized standard desktop subsystems (paths, single
// instance lock, rotating structured logger, and typed config store).
type Runtime[T any] struct {
	Paths  Paths
	Lock   *InstanceLock
	Logger *Logger
	Config *ConfigStore[T]
}

// Bootstrap initializes Paths, optional SingleInstance lock, rotating Logger,
// and ConfigStore[T] in the recommended desktop startup order.
func Bootstrap[T any](opts BootstrapOptions[T]) (*Runtime[T], error) {
	var (
		paths Paths
		err   error
	)
	if opts.BaseDir != "" {
		paths = PathsFromBase(opts.BaseDir, opts.AppID)
	} else {
		paths, err = ResolvePaths(opts.AppID)
		if err != nil {
			return nil, err
		}
	}
	if err := paths.EnsureAll(); err != nil {
		return nil, err
	}

	var lock *InstanceLock
	if opts.SingleInstance {
		lock, err = AcquireSingleInstance(paths.LockFile())
		if err != nil {
			return nil, err
		}
	}

	logger, err := NewLogger(LogOptions{
		FilePath:   paths.LogFile(),
		Level:      opts.LogLevel,
		AlsoStderr: opts.AlsoStderr,
	})
	if err != nil {
		if lock != nil {
			_ = lock.Release()
		}
		return nil, err
	}

	cfgName := opts.ConfigName
	if cfgName == "" {
		cfgName = "settings.json"
	}
	store := NewConfigStore(paths.ConfigFile(cfgName), opts.Defaults)
	if _, err := store.Load(); err != nil {
		_ = logger.Close()
		if lock != nil {
			_ = lock.Release()
		}
		return nil, fmt.Errorf("appkit: load config: %w", err)
	}

	return &Runtime[T]{
		Paths:  paths,
		Lock:   lock,
		Logger: logger,
		Config: store,
	}, nil
}

// Close flushes the logger and releases the single-instance lock.
func (r *Runtime[T]) Close() error {
	if r == nil {
		return nil
	}
	var firstErr error
	if r.Logger != nil {
		if err := r.Logger.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if r.Lock != nil {
		if err := r.Lock.Release(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
