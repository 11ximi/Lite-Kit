package appkit

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type fakePendingUpdate struct {
	version    string
	installErr error
	steps      [][2]int64
}

func (f *fakePendingUpdate) Version() string { return f.version }
func (f *fakePendingUpdate) Install(_ context.Context, progress func(downloaded, total int64)) error {
	for _, st := range f.steps {
		if progress != nil {
			progress(st[0], st[1])
		}
	}
	return f.installErr
}

type fakeUpdateBackend struct {
	enabled    bool
	currentVer string
	rolledBack string
	prerelease bool
	checkUp    PendingUpdate
	checkErr   error
	relaunched bool
	mu         sync.Mutex
}

func (b *fakeUpdateBackend) Enabled() bool          { return b.enabled }
func (b *fakeUpdateBackend) CurrentVersion() string { return b.currentVer }
func (b *fakeUpdateBackend) RolledBack() string     { return b.rolledBack }
func (b *fakeUpdateBackend) SetPrereleases(on bool) {
	b.mu.Lock()
	b.prerelease = on
	b.mu.Unlock()
}
func (b *fakeUpdateBackend) Check(context.Context) (PendingUpdate, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.checkUp, b.checkErr
}
func (b *fakeUpdateBackend) Relaunch() {
	b.mu.Lock()
	b.relaunched = true
	b.mu.Unlock()
}

func waitForPhase(t *testing.T, m *UpdateManager, want UpdatePhase) UpdateState {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		st := m.State()
		if st.Phase == want {
			return st
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for phase %v; got %+v", want, m.State())
	return UpdateState{}
}

func TestUpdateManagerUnsupportedDevBuild(t *testing.T) {
	b := &fakeUpdateBackend{enabled: false, currentVer: "dev"}
	m := NewUpdateManager(UpdateOptions{AppName: "Lite-Test", Backend: b})
	m.Start()
	defer m.Stop()

	st := m.State()
	if st.Supported || st.Phase != PhaseUnsupported {
		t.Fatalf("got %+v, want unsupported", st)
	}
}

func TestUpdateManagerManualInstallAndRelaunch(t *testing.T) {
	b := &fakeUpdateBackend{
		enabled:    true,
		currentVer: "0.1.0",
		checkUp: &fakePendingUpdate{
			version: "0.2.0",
			steps:   [][2]int64{{50, 100}, {100, 100}},
		},
	}

	var noticeMu sync.Mutex
	var notices []string
	flushed := false

	m := NewUpdateManager(UpdateOptions{
		AppName:    "Lite-Test",
		FirstCheck: time.Hour,
		Backend:    b,
		OnNotice: func(msg string, isErr bool) {
			noticeMu.Lock()
			notices = append(notices, msg)
			noticeMu.Unlock()
		},
		BeforeRelaunch: func() { flushed = true },
	})
	m.Start()
	defer m.Stop()

	m.CheckNow(true)
	st := waitForPhase(t, m, PhaseReady)
	if st.NextVersion != "0.2.0" || st.Progress != 1 {
		t.Fatalf("unexpected ready state: %+v", st)
	}

	m.Relaunch()
	if !flushed || !b.relaunched {
		t.Fatalf("expected BeforeRelaunch and Relaunch to run (flushed=%v, relaunched=%v)", flushed, b.relaunched)
	}
	noticeMu.Lock()
	defer noticeMu.Unlock()
	if len(notices) == 0 {
		t.Fatalf("expected manual install notice")
	}
}

func TestUpdateManagerBackgroundErrorStaysSilent(t *testing.T) {
	b := &fakeUpdateBackend{
		enabled:    true,
		currentVer: "0.1.0",
		checkErr:   errors.New("offline"),
	}
	notified := false
	m := NewUpdateManager(UpdateOptions{
		AppName:    "Lite-Test",
		FirstCheck: time.Hour,
		Backend:    b,
		OnNotice:   func(string, bool) { notified = true },
	})
	m.Start()
	defer m.Stop()

	m.CheckNow(false)
	waitForPhase(t, m, PhaseError)
	if notified {
		t.Fatalf("background update error should not emit user notice")
	}
}

func TestUpdateManagerRollbackStatusLine(t *testing.T) {
	b := &fakeUpdateBackend{
		enabled:    true,
		currentVer: "0.1.0",
		rolledBack: "0.2.0",
	}
	m := NewUpdateManager(UpdateOptions{AppName: "Lite-Test", FirstCheck: time.Hour, Backend: b})
	m.Start()
	defer m.Stop()

	text, isErr, busy := m.State().StatusLine("Lite-Test")
	if !isErr || busy || text == "" {
		t.Fatalf("unexpected rollback status line: text=%q isErr=%v busy=%v", text, isErr, busy)
	}
}
