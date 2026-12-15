package appkit

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// ConfigStore manages a JSON-serialized configuration struct T on disk with
// defaults and atomic writes.
type ConfigStore[T any] struct {
	mu       sync.RWMutex
	path     string
	defaults func() T
	current  T
}

// NewConfigStore creates a ConfigStore backed by path. If defaults is nil,
// the zero value of T is used.
func NewConfigStore[T any](path string, defaults func() T) *ConfigStore[T] {
	if defaults == nil {
		defaults = func() T {
			var zero T
			return zero
		}
	}
	return &ConfigStore[T]{
		path:     path,
		defaults: defaults,
		current:  defaults(),
	}
}

// Path returns the underlying config file path.
func (s *ConfigStore[T]) Path() string {
	return s.path
}

// Load reads the JSON file into memory, starting from defaults so newly added
// fields retain their default values. A missing file is not an error and leaves
// defaults intact.
func (s *ConfigStore[T]) Load() (T, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cfg := s.defaults()
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.current = cfg
			return cfg, nil
		}
		return cfg, fmt.Errorf("appkit: read config %s: %w", s.path, err)
	}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return s.current, fmt.Errorf("appkit: parse config %s: %w", s.path, err)
		}
	}
	s.current = cfg
	return cfg, nil
}

// Get returns a copy of the current in-memory configuration.
func (s *ConfigStore[T]) Get() T {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current
}

// Save atomically persists cfg to disk and updates the in-memory copy.
func (s *ConfigStore[T]) Save(cfg T) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("appkit: create config dir: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("appkit: encode config: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("appkit: create temp config: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("appkit: write temp config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("appkit: close temp config: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return fmt.Errorf("appkit: replace config %s: %w", s.path, err)
	}
	cleanup = false
	s.current = cfg
	return nil
}

// Update mutates the current configuration via fn and atomically saves it.
func (s *ConfigStore[T]) Update(fn func(*T)) (T, error) {
	cfg := s.Get()
	fn(&cfg)
	if err := s.Save(cfg); err != nil {
		return s.Get(), err
	}
	return cfg, nil
}
