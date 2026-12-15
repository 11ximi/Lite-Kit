package appkit

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPathsFromBaseAndEnsureAll(t *testing.T) {
	base := t.TempDir()
	p := PathsFromBase(base, " Lite WSL ")
	if p.AppID != "Lite-WSL" {
		t.Fatalf("AppID = %q, want %q", p.AppID, "Lite-WSL")
	}
	if err := p.EnsureAll(); err != nil {
		t.Fatalf("EnsureAll: %v", err)
	}
	for _, dir := range []string{p.ConfigDir, p.CacheDir, p.LogDir} {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			t.Fatalf("expected directory %s to exist", dir)
		}
	}
}

func TestConfigStoreDefaultsLoadSaveUpdate(t *testing.T) {
	type sampleCfg struct {
		Theme     string `json:"theme"`
		AutoStart bool   `json:"auto_start"`
		Port      int    `json:"port"`
	}

	path := filepath.Join(t.TempDir(), "settings.json")
	store := NewConfigStore(path, func() sampleCfg {
		return sampleCfg{Theme: "system", Port: 8080}
	})

	// Missing file returns defaults without error.
	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load missing: %v", err)
	}
	if got.Theme != "system" || got.Port != 8080 {
		t.Fatalf("unexpected defaults: %+v", got)
	}

	// Update persists atomically and reloads cleanly.
	updated, err := store.Update(func(c *sampleCfg) {
		c.Theme = "dark"
		c.AutoStart = true
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Theme != "dark" || !updated.AutoStart {
		t.Fatalf("unexpected updated config: %+v", updated)
	}

	reloaded, err := NewConfigStore(path, func() sampleCfg {
		return sampleCfg{Theme: "system", Port: 9999}
	}).Load()
	if err != nil {
		t.Fatalf("Reload: %v", err)
	}
	if reloaded.Theme != "dark" || !reloaded.AutoStart || reloaded.Port != 8080 {
		t.Fatalf("unexpected reloaded config: %+v", reloaded)
	}
}

func TestLoggerRotation(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "app.log")
	lg, err := NewLogger(LogOptions{
		FilePath: logPath,
		Level:    slog.LevelDebug,
		MaxBytes: 120,
	})
	if err != nil {
		t.Fatalf("NewLogger: %v", err)
	}
	defer func() { _ = lg.Close() }()

	for i := range 10 {
		lg.Info("writing log entry to trigger rotation", "iter", i)
	}
	if _, err := os.Stat(logPath + ".1"); err != nil {
		t.Fatalf("expected rotated backup %s.1 to exist: %v", logPath, err)
	}
	active, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read active log: %v", err)
	}
	if !strings.Contains(string(active), "writing log entry") {
		t.Fatalf("expected active log to contain recent entries")
	}
}

func TestSingleInstanceLock(t *testing.T) {
	lockPath := filepath.Join(t.TempDir(), "lite.lock")
	first, err := AcquireSingleInstance(lockPath)
	if err != nil {
		t.Fatalf("first AcquireSingleInstance: %v", err)
	}

	if second, err := AcquireSingleInstance(lockPath); !errors.Is(err, ErrAlreadyRunning) {
		if second != nil {
			_ = second.Release()
		}
		t.Fatalf("second AcquireSingleInstance err = %v, want ErrAlreadyRunning", err)
	}

	if err := first.Release(); err != nil {
		t.Fatalf("Release: %v", err)
	}

	third, err := AcquireSingleInstance(lockPath)
	if err != nil {
		t.Fatalf("AcquireSingleInstance after Release: %v", err)
	}
	_ = third.Release()
}

func TestBootstrapLifecycle(t *testing.T) {
	type appCfg struct {
		AutoUpdate bool `json:"auto_update"`
	}
	base := t.TempDir()
	rt, err := Bootstrap(BootstrapOptions[appCfg]{
		AppID:          "lite-demo",
		BaseDir:        base,
		Defaults:       func() appCfg { return appCfg{AutoUpdate: true} },
		SingleInstance: true,
	})
	if err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}
	if !rt.Config.Get().AutoUpdate {
		t.Fatalf("expected default AutoUpdate=true")
	}
	// Second bootstrap with same BaseDir/AppID must fail with ErrAlreadyRunning.
	if _, err := Bootstrap(BootstrapOptions[appCfg]{
		AppID:          "lite-demo",
		BaseDir:        base,
		SingleInstance: true,
	}); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("second Bootstrap err = %v, want ErrAlreadyRunning", err)
	}
	if err := rt.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}
