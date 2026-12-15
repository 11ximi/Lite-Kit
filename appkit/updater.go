package appkit

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/egoist/mygo"
)

const (
	defaultUpdateFirstCheck = 15 * time.Second
	defaultUpdateInterval   = 6 * time.Hour
	defaultUpdateTimeout    = 2 * time.Minute
	progressThrottle        = 100 * time.Millisecond
)

// UpdatePhase describes the current lifecycle stage of the auto-updater.
type UpdatePhase uint8

const (
	PhaseIdle UpdatePhase = iota
	PhaseChecking
	PhaseDownloading
	PhaseReady
	PhaseError
	PhaseUnsupported
)

// UpdateState is an immutable snapshot of auto-update status suitable for
// binding directly into a ui.Signal[appkit.UpdateState].
type UpdateState struct {
	Phase          UpdatePhase
	Supported      bool
	CurrentVersion string
	NextVersion    string
	Progress       float64 // 0..1 while downloading
	Err            string
	RolledBackFrom string
	CheckedAt      time.Time
}

// StatusLine returns a concise user-facing status string and flags indicating
// whether the line represents an error or an active background operation.
func (s UpdateState) StatusLine(appName string) (text string, isErr, busy bool) {
	if appName == "" {
		appName = "App"
	}
	switch s.Phase {
	case PhaseUnsupported:
		return "Development builds do not check for updates.", false, false
	case PhaseReady:
		return fmt.Sprintf("Version %s is installed. Restart %s to apply.", s.NextVersion, appName), false, false
	case PhaseDownloading:
		return fmt.Sprintf("Downloading version %s (%d%%)…", s.NextVersion, int(s.Progress*100+0.5)), false, true
	case PhaseChecking:
		return "Checking for updates…", false, true
	case PhaseError:
		return s.Err, true, false
	default:
		if s.RolledBackFrom != "" {
			return fmt.Sprintf("Version %s failed to start; rolled back to %s.", s.RolledBackFrom, s.CurrentVersion), true, false
		}
		if s.CurrentVersion != "" {
			return fmt.Sprintf("%s %s", appName, s.CurrentVersion), false, false
		}
		return appName, false, false
	}
}

// PendingUpdate abstracts a discovered update ready to be downloaded and
// installed in place.
type PendingUpdate interface {
	Version() string
	Install(ctx context.Context, progress func(downloaded, total int64)) error
}

// UpdateBackend abstracts mygo.Updater and mygo.App so update flows can be
// fully unit-tested without network access or process restarts.
type UpdateBackend interface {
	Enabled() bool
	CurrentVersion() string
	RolledBack() string
	SetPrereleases(on bool)
	Check(ctx context.Context) (PendingUpdate, error)
	Relaunch()
}

type mygoPendingUpdate struct {
	up *mygo.Update
}

func (m mygoPendingUpdate) Version() string { return m.up.Version }
func (m mygoPendingUpdate) Install(ctx context.Context, progress func(downloaded, total int64)) error {
	return m.up.Install(ctx, progress)
}

// MyGoUpdateBackend implements UpdateBackend using github.com/egoist/mygo.
type MyGoUpdateBackend struct{}

func (MyGoUpdateBackend) Enabled() bool          { return mygo.Updater.Enabled() }
func (MyGoUpdateBackend) CurrentVersion() string { return mygo.App.Version() }
func (MyGoUpdateBackend) RolledBack() string     { return mygo.Updater.RolledBack() }
func (MyGoUpdateBackend) SetPrereleases(on bool) { mygo.Updater.SetPrereleases(on) }
func (MyGoUpdateBackend) Relaunch()              { mygo.App.Relaunch() }
func (MyGoUpdateBackend) Check(ctx context.Context) (PendingUpdate, error) {
	up, err := mygo.Updater.Check(ctx)
	if err != nil || up == nil {
		return nil, err
	}
	return mygoPendingUpdate{up: up}, nil
}

// UpdateOptions configures UpdateManager behavior.
type UpdateOptions struct {
	AppName        string
	FirstCheck     time.Duration
	Interval       time.Duration
	Timeout        time.Duration
	Prereleases    bool
	AutoEnabled    func() bool // Optional gate for periodic background checks (defaults to true).
	Backend        UpdateBackend
	Logger         *slog.Logger
	OnChange       func(UpdateState)            // Called whenever UpdateState changes (may be called from a worker goroutine; dispatch to UI thread as needed).
	OnNotice       func(msg string, isErr bool) // Called only for user-initiated check feedback (up-to-date, installed, or error).
	BeforeRelaunch func()                       // Optional hook to flush settings/state before restarting.
}

// UpdateManager coordinates non-intrusive background update checks, signed
// in-place installation, and user-initiated restarts.
type UpdateManager struct {
	opts    UpdateOptions
	backend UpdateBackend

	mu     sync.Mutex
	state  UpdateState
	cancel context.CancelFunc
	started bool
}

// NewUpdateManager constructs an UpdateManager with sensible production
// defaults (15s initial delay, 6h interval, 2m timeout, stable releases only).
func NewUpdateManager(opts UpdateOptions) *UpdateManager {
	if opts.AppName == "" {
		opts.AppName = "App"
	}
	if opts.FirstCheck <= 0 {
		opts.FirstCheck = defaultUpdateFirstCheck
	}
	if opts.Interval <= 0 {
		opts.Interval = defaultUpdateInterval
	}
	if opts.Timeout <= 0 {
		opts.Timeout = defaultUpdateTimeout
	}
	if opts.AutoEnabled == nil {
		opts.AutoEnabled = func() bool { return true }
	}
	backend := opts.Backend
	if backend == nil {
		backend = MyGoUpdateBackend{}
	}
	return &UpdateManager{
		opts:    opts,
		backend: backend,
		state: UpdateState{
			Phase:          PhaseIdle,
			CurrentVersion: backend.CurrentVersion(),
		},
	}
}

// State returns a snapshot of the current update state.
func (m *UpdateManager) State() UpdateState {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state
}

// Start initializes updater capability detection and begins the periodic
// background check loop when supported. Safe to call once on app ready.
func (m *UpdateManager) Start() {
	m.mu.Lock()
	if m.started {
		m.mu.Unlock()
		return
	}
	m.started = true
	m.state.CurrentVersion = m.backend.CurrentVersion()
	m.state.RolledBackFrom = m.backend.RolledBack()
	if !m.backend.Enabled() {
		m.state.Supported = false
		m.state.Phase = PhaseUnsupported
		snap := m.state
		m.mu.Unlock()
		m.emitChange(snap)
		return
	}
	m.state.Supported = true
	m.state.Phase = PhaseIdle
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	snap := m.state
	m.mu.Unlock()

	m.backend.SetPrereleases(m.opts.Prereleases)
	m.emitChange(snap)
	go m.loop(ctx)
}

// Stop halts the background check loop cleanly.
func (m *UpdateManager) Stop() {
	m.mu.Lock()
	cancel := m.cancel
	m.cancel = nil
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// CheckNow triggers an update check immediately. When manual is true,
// up-to-date, installed, and error outcomes are emitted to OnNotice; when
// manual is false, background errors stay silent and only logged.
func (m *UpdateManager) CheckNow(manual bool) {
	m.mu.Lock()
	if !m.state.Supported {
		m.mu.Unlock()
		return
	}
	if m.state.Phase == PhaseChecking || m.state.Phase == PhaseDownloading || m.state.Phase == PhaseReady {
		m.mu.Unlock()
		return
	}
	m.state.Phase = PhaseChecking
	m.state.Err = ""
	m.state.Progress = 0
	snap := m.state
	m.mu.Unlock()

	m.emitChange(snap)
	go m.runCheck(manual)
}

// Relaunch runs BeforeRelaunch (if set) and restarts the app into the newly
// installed version. No-op unless an update is ready.
func (m *UpdateManager) Relaunch() {
	if m.State().Phase != PhaseReady {
		return
	}
	if m.opts.BeforeRelaunch != nil {
		m.opts.BeforeRelaunch()
	}
	m.backend.Relaunch()
}

func (m *UpdateManager) loop(ctx context.Context) {
	timer := time.NewTimer(m.opts.FirstCheck)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if m.opts.AutoEnabled() {
				m.CheckNow(false)
			}
			timer.Reset(m.opts.Interval)
		}
	}
}

func (m *UpdateManager) runCheck(manual bool) {
	ctx, cancel := context.WithTimeout(context.Background(), m.opts.Timeout)
	defer cancel()

	up, err := m.backend.Check(ctx)
	if err != nil {
		m.logWarn("checking for updates failed", "err", err)
		msg := "Couldn't check for updates."
		m.mu.Lock()
		m.state.Phase = PhaseError
		m.state.Err = msg
		snap := m.state
		m.mu.Unlock()
		m.emitChange(snap)
		if manual {
			m.emitNotice(msg, true)
		}
		return
	}

	if up == nil {
		m.mu.Lock()
		m.state.Phase = PhaseIdle
		m.state.CheckedAt = time.Now()
		cur := m.state.CurrentVersion
		snap := m.state
		m.mu.Unlock()
		m.emitChange(snap)
		if manual {
			m.emitNotice(fmt.Sprintf("%s %s is up to date.", m.opts.AppName, cur), false)
		}
		return
	}

	nextVer := up.Version()
	m.mu.Lock()
	m.state.Phase = PhaseDownloading
	m.state.NextVersion = nextVer
	m.state.Progress = 0
	m.state.CheckedAt = time.Now()
	snap := m.state
	m.mu.Unlock()
	m.emitChange(snap)

	m.runInstall(up, manual)
}

func (m *UpdateManager) runInstall(up PendingUpdate, manual bool) {
	ctx, cancel := context.WithTimeout(context.Background(), m.opts.Timeout)
	defer cancel()

	var lastEmit time.Time
	err := up.Install(ctx, func(done, total int64) {
		if total <= 0 {
			return
		}
		p := float64(done) / float64(total)
		if p < 0 {
			p = 0
		}
		if p > 1 {
			p = 1
		}
		if time.Since(lastEmit) < progressThrottle && p < 1 {
			return
		}
		lastEmit = time.Now()
		m.mu.Lock()
		m.state.Progress = p
		snap := m.state
		m.mu.Unlock()
		m.emitChange(snap)
	})

	if err != nil {
		m.logWarn("installing update failed", "version", up.Version(), "err", err)
		msg := fmt.Sprintf("Couldn't install update %s.", up.Version())
		m.mu.Lock()
		m.state.Phase = PhaseError
		m.state.Progress = 0
		m.state.Err = msg
		snap := m.state
		m.mu.Unlock()
		m.emitChange(snap)
		if manual {
			m.emitNotice(msg, true)
		}
		return
	}

	m.mu.Lock()
	m.state.Phase = PhaseReady
	m.state.Progress = 1
	m.state.NextVersion = up.Version()
	m.state.Err = ""
	snap := m.state
	m.mu.Unlock()
	m.emitChange(snap)
	if manual {
		m.emitNotice(fmt.Sprintf("%s %s is installed. Restart to apply.", m.opts.AppName, up.Version()), false)
	}
}

func (m *UpdateManager) emitChange(s UpdateState) {
	if m.opts.OnChange != nil {
		m.opts.OnChange(s)
	}
}

func (m *UpdateManager) emitNotice(msg string, isErr bool) {
	if m.opts.OnNotice != nil {
		m.opts.OnNotice(msg, isErr)
	}
}

func (m *UpdateManager) logWarn(msg string, args ...any) {
	if m.opts.Logger != nil {
		m.opts.Logger.Warn(msg, args...)
	}
}
