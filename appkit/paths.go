// Package appkit provides dependency-light desktop application primitives
// (paths, typed config, structured file logging, and single-instance locking)
// shared across Lite-* applications. It intentionally avoids third-party UI
// dependencies so it remains stable across MyGo upgrades.
package appkit

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Paths holds the standard OS-specific directories for a desktop application.
type Paths struct {
	AppID     string
	ConfigDir string
	CacheDir  string
	LogDir    string
}

// ResolvePaths computes standard config, cache, and log directories for appID
// using os.UserConfigDir and os.UserCacheDir.
func ResolvePaths(appID string) (Paths, error) {
	id := sanitizeAppID(appID)
	if id == "" {
		return Paths{}, fmt.Errorf("appkit: appID must not be empty")
	}

	cfgRoot, err := os.UserConfigDir()
	if err != nil {
		return Paths{}, fmt.Errorf("appkit: resolve user config dir: %w", err)
	}
	cacheRoot, err := os.UserCacheDir()
	if err != nil {
		return Paths{}, fmt.Errorf("appkit: resolve user cache dir: %w", err)
	}

	cfgDir := filepath.Join(cfgRoot, id)
	cacheDir := filepath.Join(cacheRoot, id)
	return Paths{
		AppID:     id,
		ConfigDir: cfgDir,
		CacheDir:  cacheDir,
		LogDir:    filepath.Join(cacheDir, "logs"),
	}, nil
}

// PathsFromBase creates isolated Paths rooted under baseDir, useful for
// portable installs and unit tests.
func PathsFromBase(baseDir, appID string) Paths {
	id := sanitizeAppID(appID)
	return Paths{
		AppID:     id,
		ConfigDir: filepath.Join(baseDir, id, "config"),
		CacheDir:  filepath.Join(baseDir, id, "cache"),
		LogDir:    filepath.Join(baseDir, id, "logs"),
	}
}

// EnsureAll creates ConfigDir, CacheDir, and LogDir if they do not exist.
func (p Paths) EnsureAll() error {
	for _, dir := range []string{p.ConfigDir, p.CacheDir, p.LogDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("appkit: mkdir %s: %w", dir, err)
		}
	}
	return nil
}

// ConfigFile returns the full path to a file inside ConfigDir.
func (p Paths) ConfigFile(name string) string {
	return filepath.Join(p.ConfigDir, name)
}

// LogFile returns the default log file path inside LogDir.
func (p Paths) LogFile() string {
	return filepath.Join(p.LogDir, p.AppID+".log")
}

// LockFile returns the single-instance lock file path inside CacheDir.
func (p Paths) LockFile() string {
	return filepath.Join(p.CacheDir, p.AppID+".lock")
}

func sanitizeAppID(s string) string {
	s = strings.TrimSpace(s)
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		case r == ' ':
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), ".-")
}
