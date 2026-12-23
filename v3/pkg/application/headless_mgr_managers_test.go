//go:build !ios && !android

package application

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/events"
)

func TestHeadlessMgrClipboard(t *testing.T) {
	h := newHarness(t)
	cb := h.app.Clipboard
	ok := cb.SetText("hello")
	text, readOK := cb.Text()
	cb.clipboard.impl.(*mockClipboard).Fail = true
	failed := cb.SetText("other")
	_, readFailed := cb.Text()
	if !ok || !readOK || text != "hello" || failed || readFailed {
		t.Error("clipboard results changed")
	}
	h.snapshot("manager/clipboard", h.rec.Calls())

	// The platform clipboard is created lazily and reused.
	cb.clipboard = nil
	first := cb.getClipboard()
	if first == nil || first.impl == nil || cb.getClipboard() != first {
		t.Error("lazy clipboard creation changed")
	}
}

func TestHeadlessMgrEnvironment(t *testing.T) {
	h := newHarness(t)
	for _, name := range []string{"HYPRLAND_INSTANCE_SIGNATURE", "SWAYSOCK"} {
		t.Setenv(name, "")
	}
	h.plat.DarkMode = true
	h.plat.AccentColor = "rgb(1,2,3)"
	if !h.app.Env.IsDarkMode() || h.app.Env.GetAccentColor() != "rgb(1,2,3)" {
		t.Error("platform values not forwarded")
	}
	info := h.app.Env.Info()
	if info.OS != runtime.GOOS || info.Arch != runtime.GOARCH || info.Debug != h.app.isDebugMode || info.PlatformInfo == nil && runtime.GOOS == "linux" {
		t.Errorf("info = %+v", info)
	}
	ffm, _ := info.PlatformInfo["focusFollowsMouse"].(bool)
	if got := h.app.Env.HasFocusFollowsMouse(); got != (runtime.GOOS == "linux" && ffm) {
		t.Errorf("HasFocusFollowsMouse = %v", got)
	}

	h.app.impl = nil
	defer func() { h.app.impl = h.plat }()
	if h.app.Env.IsDarkMode() || h.app.Env.GetAccentColor() != "rgb(0,122,255)" {
		t.Error("defaults without a platform application changed")
	}
}

func TestHeadlessMgrAutostartManager(t *testing.T) {
	h := newHarness(t)
	mock := h.app.Autostart.impl.(*mockAutostart)
	mock.Status = AutostartStatus{Enabled: true, Path: "p", Strategy: AutostartStrategyXDGAutostart}

	if err := errors.Join(h.app.Autostart.Enable(),
		h.app.Autostart.EnableWithOptions(AutostartOptions{Identifier: "id", Arguments: []string{"-x"}}),
		h.app.Autostart.Disable()); err != nil {
		t.Fatal(err)
	}
	enabled, err := h.app.Autostart.IsEnabled()
	status, statusErr := h.app.Autostart.Status()
	if !enabled || err != nil || statusErr != nil || status != mock.Status {
		t.Errorf("enabled=%v status=%+v err=%v %v", enabled, status, err, statusErr)
	}
	mock.Err = errors.New("x")
	if enabled, err := h.app.Autostart.IsEnabled(); enabled || err != mock.Err {
		t.Errorf("IsEnabled on error = %v, %v", enabled, err)
	}
	h.snapshot("manager/autostart", h.rec.Calls())
}

func TestHeadlessMgrWriteFileAtomicFailures(t *testing.T) {
	dir := t.TempDir()
	if err := writeFileAtomic(filepath.Join(dir, "missing", "f"), []byte("x"), 0o600); err == nil {
		t.Error("expected an error for a missing directory")
	}
	// Renaming onto a directory fails and must not leave the temp file behind.
	target := filepath.Join(dir, "d")
	if err := os.MkdirAll(filepath.Join(target, "keep"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeFileAtomic(target, []byte("x"), 0o600); err == nil {
		t.Error("expected an error renaming onto a directory")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Errorf("entries = %v, %v", entries, err)
	}
	exe, err := resolvedExecutable()
	if err != nil || !filepath.IsAbs(exe) {
		t.Errorf("resolvedExecutable = %q, %v", exe, err)
	}
}

// mgrShortcuts fails registration for chosen ids, unlike the shared mock, which
// fails everything.
type mgrShortcuts struct {
	mockGlobalShortcut
	failIDs map[int]bool
}

func (m *mgrShortcuts) register(id int, accel *accelerator) error {
	err := m.mockGlobalShortcut.register(id, accel)
	if m.failIDs[id] {
		return errors.New("taken")
	}
	return err
}

func TestHeadlessMgrGlobalShortcuts(t *testing.T) {
	h := newHarness(t)
	reports := mgrCaptureReports(h)
	mock := &mgrShortcuts{mockGlobalShortcut: mockGlobalShortcut{rec: h.rec}, failIDs: map[int]bool{1: true}}
	manager := h.app.GlobalShortcut
	manager.impl = mock
	errs := []string{}
	try := func(err error) {
		if err == nil {
			errs = append(errs, "")
		} else {
			errs = append(errs, err.Error())
		}
	}
	fired := make(chan string, 1)
	callback := func(name string) func() { return func() { fired <- name } }

	try(manager.UnregisterAll()) // nothing registered
	try(manager.Register("Shift+a", callback("a")))
	try(manager.Register("Shift+b", callback("b"))) // id 1, rejected at flush
	try(manager.Register("Shift+c", callback("c")))
	try(manager.Unregister("Shift+c")) // before start: no platform call
	beforeStart := h.rec.Take()
	manager.flushPending()
	manager.flushPending()
	afterFlush := manager.GetAll()

	manager.dispatch(0)
	name := mgrWait(t, fired, "shortcut")
	manager.dispatch(1)

	mock.failIDs[3] = true
	try(manager.Register("Shift+d", callback("d")))
	try(manager.Register("Shift+d", callback("d"))) // id 4: the rollback frees the name
	mock.Err = errors.New("os")
	try(manager.Unregister("Shift+d"))
	// The entry is dropped even though the platform refused.
	stillD := manager.IsRegistered("Shift+d")
	try(manager.UnregisterAll())
	remaining := manager.GetAll()

	h.snapshot("manager/global_shortcuts", map[string]any{
		"beforeStart": beforeStart, "calls": h.rec.Calls(), "errors": errs, "reports": reports.all(),
		"afterFlush": afterFlush, "fired": name, "registeredAfterFailedUnregister": stillD,
		"remaining": remaining,
	})
}

func TestHeadlessMgrGlobalShortcutFlushWithNothingPending(t *testing.T) {
	h := newHarness(t)
	h.app.GlobalShortcut.flushPending()
	if !h.app.GlobalShortcut.started || len(h.rec.Calls()) != 0 {
		t.Error("flushPending changed")
	}
}

type mgrEventSink chan string

func (s mgrEventSink) DispatchWailsEvent(event *CustomEvent) {
	data, _ := json.Marshal(event.Data)
	s <- event.Name + " " + string(data)
}

var mgrRegisterTypedEvent = sync.OnceFunc(func() { RegisterEvent[string]("headless_mgr:typed") })

func TestHeadlessMgrCustomEvents(t *testing.T) {
	mgrRegisterTypedEvent()
	h := newHarness(t)
	reports := mgrCaptureReports(h)
	sink := make(mgrEventSink, 16)
	h.app.wailsEventListeners = []WailsEventListener{sink}

	got := make(chan any, 16)
	off := h.app.Event.On("e", func(e *CustomEvent) { got <- e.Data })
	received := []any{}
	cancelled := []bool{}
	sent := []string{}
	emit := func(data ...any) {
		cancelled = append(cancelled, h.app.Event.Emit("e", data...))
		received = append(received, mgrWait(t, got, "listener"))
		sent = append(sent, mgrWait(t, sink, "frontend dispatch"))
	}
	emit()
	emit("one")
	emit("one", 2)
	off()

	twice := make(chan any, 4)
	h.app.Event.OnMultiple("m", func(e *CustomEvent) { twice <- e.Data }, 1)
	h.app.Event.EmitEvent(&CustomEvent{Name: "m", Data: 1})
	mgrWait(t, twice, "first")
	h.app.Event.EmitEvent(&CustomEvent{Name: "m", Data: 2})
	h.app.Event.On("x", func(*CustomEvent) {})
	h.app.Event.Off("x")
	h.app.Event.Reset()
	listeners := len(h.app.customEventProcessor.listeners)

	mismatch := h.app.Event.Emit("headless_mgr:typed", 5)
	mismatchEvent := h.app.Event.EmitEvent(&CustomEvent{Name: "headless_mgr:typed", Data: 5})

	// Delivery to the transports is asynchronous: let it finish before
	// replacing them.
	for range 2 {
		mgrWait(t, sink, "frontend dispatch")
	}

	// A cancelled event stops at the listener that cancelled it.
	h.app.wailsEventListeners = []WailsEventListener{mgrCanceller{}, sink}
	event := &CustomEvent{Name: "c"}
	h.app.Event.dispatch(event)

	// The strictevents tag adds "unregistered event" warnings, once per process.
	mismatches := slices.DeleteFunc(reports.all(), func(report string) bool {
		return strings.Contains(report, "unregistered event name")
	})

	h.snapshot("manager/custom_events", map[string]any{
		"received": received, "cancelled": cancelled, "frontend": sent,
		"listenersAfterReset": listeners, "typeMismatchCancelled": []bool{mismatch, mismatchEvent},
		"reports": mismatches,
	})
	if len(sink) != 0 {
		t.Errorf("cancelled event reached the next transport: %s", <-sink)
	}
	if len(twice) != 0 {
		t.Error("OnMultiple delivered too often")
	}
}

type mgrCanceller struct{}

func (mgrCanceller) DispatchWailsEvent(e *CustomEvent) { e.Cancel() }

func TestHeadlessMgrApplicationEvents(t *testing.T) {
	h := newHarness(t)
	log := &mgrLog{}
	delivered := make(chan string, 8)
	kind := events.Common.ApplicationStarted

	offListener := h.app.Event.OnApplicationEvent(kind, func(*ApplicationEvent) { delivered <- "listener" })
	mgrEventually(t, "platform subscription", func() bool {
		return len(mgrCallsWith(h.rec.Calls(), "app.on(")) == 1
	})
	offHook := h.app.Event.RegisterApplicationEventHook(kind, func(*ApplicationEvent) { log.add("hook") })

	h.app.Event.handleApplicationEvent(newApplicationEvent(kind))
	log.add(mgrWait(t, delivered, "listener"))

	cancel := h.app.Event.RegisterApplicationEventHook(kind, func(e *ApplicationEvent) {
		log.add("cancelling hook")
		e.Cancel()
	})
	h.app.Event.handleApplicationEvent(newApplicationEvent(kind))
	cancel()
	offHook()
	offListener()
	h.app.Event.handleApplicationEvent(newApplicationEvent(kind))

	// Without a platform application the listener is only recorded.
	h.app.impl = nil
	h.app.Event.OnApplicationEvent(kind, func(*ApplicationEvent) {})()
	h.app.impl = h.plat

	want := "hook,listener,hook,cancelling hook"
	if got := strings.Join(log.all(), ","); got != want {
		t.Errorf("log = %s, want %s", got, want)
	}
	if len(delivered) != 0 {
		t.Error("removed or cancelled listener ran")
	}
}

type mgrLock struct {
	sent     []string
	released int
}

func (l *mgrLock) acquire(string) error     { return nil }
func (l *mgrLock) release()                 { l.released++ }
func (l *mgrLock) notify(data string) error { l.sent = append(l.sent, data); return nil }

func TestHeadlessMgrSingleInstanceNotify(t *testing.T) {
	const launchURL = "wails-test://opened"
	original := launchURLCapture
	launchURLCapture = func() string { return launchURL }
	t.Cleanup(func() { launchURLCapture = original })

	lock := &mgrLock{}
	options := &SingleInstanceOptions{AdditionalData: map[string]string{"k": "v"}}
	manager := &singleInstanceManager{options: options, lock: lock}
	if err := manager.notifyFirstInstance(); err != nil {
		t.Fatal(err)
	}
	options.EncryptionKey = [32]byte{1}
	if err := manager.notifyFirstInstance(); err != nil {
		t.Fatal(err)
	}
	manager.cleanup()
	if len(lock.sent) != 2 || lock.released != 1 {
		t.Fatalf("lock = %+v", lock)
	}
	plain := lock.sent[0]
	decrypted, err := decrypt(options.EncryptionKey, lock.sent[1])
	if err != nil || string(decrypted) != plain {
		t.Errorf("encrypted payload differs: %v", err)
	}
	var data SecondInstanceData
	if err := json.Unmarshal([]byte(plain), &data); err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	if data.WorkingDir != wd || data.AdditionalData["k"] != "v" || len(data.Args) != len(os.Args)+1 {
		t.Errorf("data = %+v", data)
	}
	if len(data.Args) == 0 {
		t.Fatal("Args is empty")
	}
	if got := data.Args[len(data.Args)-1]; got != launchURL {
		t.Errorf("last arg = %q, want %q", got, launchURL)
	}
}
