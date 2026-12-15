package appkit

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// ErrAlreadyRunning is returned by AcquireSingleInstance when another instance
// of the application holds the OS lock.
var ErrAlreadyRunning = errors.New("appkit: another instance is already running")

// InstanceLock represents an OS-enforced single-instance lock that is
// automatically released by the OS if the process exits or crashes.
type InstanceLock struct {
	file *os.File
	path string
}

// AcquireSingleInstance acquires a non-blocking exclusive OS file lock at
// lockPath. Call Release() during graceful shutdown.
func AcquireSingleInstance(lockPath string) (*InstanceLock, error) {
	if lockPath == "" {
		return nil, fmt.Errorf("appkit: lockPath must not be empty")
	}
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o755); err != nil {
		return nil, fmt.Errorf("appkit: create lock dir: %w", err)
	}
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("appkit: open lock file %s: %w", lockPath, err)
	}
	if err := tryLockFile(f); err != nil {
		_ = f.Close()
		return nil, err
	}
	_ = f.Truncate(0)
	_, _ = f.Seek(0, 0)
	_, _ = f.WriteString(strconv.Itoa(os.Getpid()) + "\n")
	return &InstanceLock{file: f, path: lockPath}, nil
}

// Release unlocks and closes the instance lock file.
func (l *InstanceLock) Release() error {
	if l == nil || l.file == nil {
		return nil
	}
	unlockErr := unlockFile(l.file)
	closeErr := l.file.Close()
	l.file = nil
	if unlockErr != nil {
		return unlockErr
	}
	return closeErr
}
