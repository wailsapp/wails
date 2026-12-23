//go:build linux && !android

package notifications

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type notifyCall struct {
	App      string
	Replaces uint32
	Icon     string
	Summary  string
	Body     string
	Actions  []string
	Hints    map[string]any
	Timeout  int32
}

// fakeDaemon implements org.freedesktop.Notifications on the private bus.
type fakeDaemon struct {
	mu        sync.Mutex
	conn      *dbus.Conn
	calls     []notifyCall
	closed    []uint32
	next      uint32
	caps      []string
	notifyErr bool
	closeErr  bool
}

func (f *fakeDaemon) GetCapabilities() ([]string, *dbus.Error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.caps, nil
}

func (f *fakeDaemon) Notify(app string, replaces uint32, icon, summary, body string, actions []string, hints map[string]dbus.Variant, timeout int32) (uint32, *dbus.Error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.notifyErr {
		return 0, dbus.NewError("test.Failed", []any{"refused"})
	}
	values := map[string]any{}
	for k, v := range hints {
		values[k] = v.Value()
	}
	f.calls = append(f.calls, notifyCall{app, replaces, icon, summary, body, actions, values, timeout})
	if replaces != 0 {
		return replaces, nil
	}
	f.next++
	return f.next, nil
}

func (f *fakeDaemon) CloseNotification(id uint32) *dbus.Error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closeErr {
		return dbus.NewError("test.Failed", []any{"refused"})
	}
	f.closed = append(f.closed, id)
	return nil
}

func (f *fakeDaemon) snapshot() ([]notifyCall, []uint32) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.calls), slices.Clone(f.closed)
}

func (f *fakeDaemon) emit(t *testing.T, member string, values ...any) {
	t.Helper()
	require.NoError(t, f.conn.Emit(dbusNotificationPath, dbusNotificationInterface+"."+member, values...))
}

func startFakeDaemon(t *testing.T, caps ...string) *fakeDaemon {
	t.Helper()
	if privateBusAddress == "" {
		t.Skip("dbus-daemon is not available")
	}
	conn, err := dbus.Connect(privateBusAddress)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	f := &fakeDaemon{conn: conn, caps: caps}
	require.NoError(t, conn.Export(f, dbusNotificationPath, dbusNotificationInterface))
	reply, err := conn.RequestName(dbusNotificationInterface, dbus.NameFlagDoNotQueue)
	require.NoError(t, err)
	require.Equal(t, dbus.RequestNameReplyPrimaryOwner, reply)
	return f
}

// useService installs a fresh service around a fresh notifier as the singleton.
func useService(t *testing.T) (*NotificationService, *linuxNotifier, chan NotificationResult) {
	t.Helper()
	ln := &linuxNotifier{
		appName:         "snapshot-app",
		categories:      map[string]NotificationCategory{},
		notifications:   map[uint32]*notificationData{},
		scheduledTimers: map[string]*time.Timer{},
	}
	ns := &NotificationService{impl: ln}
	notificationServiceLock.Lock()
	previous := NotificationService_
	NotificationService_ = ns
	notificationServiceLock.Unlock()
	t.Cleanup(func() {
		notificationServiceLock.Lock()
		NotificationService_ = previous
		notificationServiceLock.Unlock()
	})
	results := make(chan NotificationResult, 8)
	ns.OnNotificationResponse(func(r NotificationResult) { results <- r })
	return ns, ln, results
}

func startService(t *testing.T) (*NotificationService, *linuxNotifier, chan NotificationResult) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	ns, ln, results := useService(t)
	conn, err := dbus.ConnectSessionBus()
	require.NoError(t, err)
	ln.conn = conn
	ctx, cancel := context.WithCancel(context.Background())
	ln.cancel = cancel
	require.NoError(t, ln.setupSignalHandling(ctx))
	t.Cleanup(func() { _ = ns.ServiceShutdown() })
	return ns, ln, results
}

func receive(t *testing.T, results chan NotificationResult) NotificationResult {
	t.Helper()
	select {
	case r := <-results:
		return r
	case <-time.After(5 * time.Second):
		t.Fatal("no notification response")
		return NotificationResult{}
	}
}

func TestNotifyWireFormat(t *testing.T) {
	daemon := startFakeDaemon(t)
	ns, _, _ := startService(t)

	dir := t.TempDir()
	var attachments []NotificationAttachment
	for _, name := range []string{"notes.txt", "a.PNG", "b.jpg"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), nil, 0o600))
		attachments = append(attachments, NotificationAttachment{Path: filepath.Join(dir, name)})
	}
	require.NoError(t, ns.SendNotification(NotificationOptions{ID: "plain", Title: "T", Body: "B"}))
	require.NoError(t, ns.SendNotification(NotificationOptions{
		ID: "rich", Title: "T2", Subtitle: "Sub", Body: "B2", CategoryID: "cat",
		Data:        map[string]any{"k": "v"},
		Sound:       &NotificationSound{Name: "ping"},
		Attachments: attachments,
		ThreadID:    "thread", InterruptionLevel: InterruptionLevelCritical,
	}))
	require.NoError(t, ns.SendNotification(NotificationOptions{
		ID: "quiet", Title: "T3", Sound: &NotificationSound{Silent: true, Name: "ignored"},
		ThreadID: "thread", InterruptionLevel: InterruptionLevelPassive,
	}))
	require.NoError(t, ns.SendNotification(NotificationOptions{ID: "ts", Title: "T4", InterruptionLevel: InterruptionLevelTimeSensitive, Sound: &NotificationSound{}}))
	require.NoError(t, ns.SendNotification(NotificationOptions{ID: "active", Title: "T5", InterruptionLevel: InterruptionLevelActive, Data: map[string]any{"bad": func() {}}}))

	calls, _ := daemon.snapshot()
	basic := []string{"default", "Default"}
	assert.Equal(t, []notifyCall{
		{"snapshot-app", 0, "", "T", "B", basic, map[string]any{"x-notification-id": "plain"}, -1},
		{"snapshot-app", 0, "", "T2", "Sub\nB2", basic, map[string]any{
			"x-notification-id": "rich", "x-category-id": "cat", "x-user-data": `{"k":"v"}`, "sound-name": "ping",
			"image-path": filepath.Join(dir, "a.PNG"), "x-wails-thread-id": "thread", "urgency": byte(2),
		}, -1},
		{"snapshot-app", 0, "", "T3", "", basic, map[string]any{
			"x-notification-id": "quiet", "suppress-sound": true, "category": "thread",
			"x-wails-thread-id": "thread", "urgency": byte(0),
		}, -1},
		{"snapshot-app", 0, "", "T4", "", basic, map[string]any{"x-notification-id": "ts", "urgency": byte(2)}, -1},
		{"snapshot-app", 0, "", "T5", "", basic, map[string]any{"x-notification-id": "active"}, -1},
	}, calls)
}

func TestActionsUpdateAndResponses(t *testing.T) {
	daemon := startFakeDaemon(t)
	ns, ln, results := startService(t)
	ln.actions = true
	require.NoError(t, ns.RegisterNotificationCategory(NotificationCategory{ID: "cat", Actions: []NotificationAction{{ID: "yes", Title: "Yes"}, {ID: "no", Title: "No"}}}))

	options := NotificationOptions{ID: "n", Title: "T", Subtitle: "S", Body: "B", CategoryID: "cat", Data: map[string]any{"a": "b"}}
	require.NoError(t, ns.SendNotificationWithActions(options))
	require.NoError(t, ns.UpdateNotification(options))
	require.NoError(t, ns.SendNotificationWithActions(NotificationOptions{ID: "other", Title: "T", CategoryID: "missing"}))
	require.NoError(t, ns.SendNotificationWithActions(NotificationOptions{ID: "none", Title: "T"}))
	require.NoError(t, ns.UpdateNotification(NotificationOptions{ID: "none", Title: "T2"}))

	calls, _ := daemon.snapshot()
	require.Len(t, calls, 5)
	assert.Equal(t, []string{"default", "Default", "yes", "Yes", "no", "No"}, calls[0].Actions)
	assert.Equal(t, uint32(1), calls[1].Replaces)
	assert.Equal(t, []string{"default", "Default"}, calls[2].Actions)
	assert.Equal(t, "missing", calls[2].Hints["x-category-id"])
	assert.Equal(t, uint32(3), calls[4].Replaces)

	// Malformed and unknown signals are ignored; the signals that follow still arrive.
	daemon.emit(t, "ActionInvoked", uint32(1))
	daemon.emit(t, "ActionInvoked", "1", "yes")
	daemon.emit(t, "ActionInvoked", uint32(1), uint32(5))
	daemon.emit(t, "ActionInvoked", uint32(99), "yes")
	daemon.emit(t, "NotificationClosed", uint32(1))
	daemon.emit(t, "NotificationClosed", "1", uint32(2))
	daemon.emit(t, "NotificationClosed", uint32(99), uint32(2))
	daemon.emit(t, "ActionInvoked", uint32(1), "yes")
	assert.Equal(t, NotificationResult{Response: NotificationResponse{
		ID: "n", ActionIdentifier: "yes", CategoryID: "cat", Title: "T", Subtitle: "S", Body: "B",
		UserInfo: map[string]any{"a": "b"},
	}}, receive(t, results))
	daemon.emit(t, "ActionInvoked", uint32(2), "default")
	assert.Equal(t, DefaultActionIdentifier, receive(t, results).Response.ActionIdentifier)
	daemon.emit(t, "ActionInvoked", uint32(3), "unmapped")
	assert.Equal(t, "unmapped", receive(t, results).Response.ActionIdentifier)
	assert.Empty(t, results)
}

func TestClosedSignalReasons(t *testing.T) {
	daemon := startFakeDaemon(t)
	ns, ln, results := startService(t)
	for _, id := range []string{"a", "b", "c"} {
		require.NoError(t, ns.SendNotification(NotificationOptions{ID: id, Title: id}))
	}
	daemon.emit(t, "NotificationClosed", uint32(1), uint32(1))
	daemon.emit(t, "NotificationClosed", uint32(2), "not a reason")
	daemon.emit(t, "NotificationClosed", uint32(3), uint32(2))
	// Without the actions capability only a dismissal (reason 2) is a click.
	assert.Equal(t, "c", receive(t, results).Response.ID)
	ln.notificationsLock.RLock()
	defer ln.notificationsLock.RUnlock()
	assert.Empty(t, ln.notifications)
	assert.Empty(t, results)
}

func TestRemoval(t *testing.T) {
	daemon := startFakeDaemon(t)
	ns, ln, _ := startService(t)
	send := func(id string) {
		require.NoError(t, ns.SendNotification(NotificationOptions{ID: id, Title: id}))
	}
	for _, id := range []string{"a", "b", "c", "d"} {
		send(id)
	}
	require.NoError(t, ns.RemovePendingNotification("a"))
	require.NoError(t, ns.RemoveDeliveredNotification("b"))
	require.NoError(t, ns.RemoveNotification("c"))
	require.NoError(t, ns.RemoveNotification("unknown"))
	_, closed := daemon.snapshot()
	assert.Equal(t, []uint32{1, 2, 3}, closed)
	// Closing does not drop the tracking entry; the daemon's signal does.
	assert.Len(t, ln.notifications, 4)

	require.NoError(t, ns.RemoveAllPendingNotifications())
	_, closed = daemon.snapshot()
	assert.ElementsMatch(t, []uint32{1, 2, 3, 1, 2, 3, 4}, closed)
	require.NoError(t, ns.RemoveAllDeliveredNotifications())
	_, closed = daemon.snapshot()
	assert.Len(t, closed, 11)

	daemon.mu.Lock()
	daemon.closeErr, daemon.notifyErr = true, true
	daemon.mu.Unlock()
	assert.EqualError(t, ns.RemoveNotification("a"), "failed to close notification: refused")
	assert.NoError(t, ns.RemoveAllPendingNotifications())
	assert.EqualError(t, ns.SendNotification(NotificationOptions{ID: "x", Title: "x"}), "failed to send notification: refused")
}

func TestScheduledDelivery(t *testing.T) {
	daemon := startFakeDaemon(t)
	ns, ln, _ := startService(t)
	require.NoError(t, ns.RegisterNotificationCategory(NotificationCategory{ID: "cat"}))
	later := &NotificationSchedule{DelaySeconds: 3600}
	require.NoError(t, ns.SendNotification(NotificationOptions{ID: "p", Title: "p", Schedule: later}))
	require.NoError(t, ns.SendNotification(NotificationOptions{ID: "p", Title: "p", Schedule: later}))
	require.NoError(t, ns.SendNotificationWithActions(NotificationOptions{ID: "q", Title: "q", CategoryID: "cat", Schedule: later}))
	require.NoError(t, ns.SendNotification(NotificationOptions{ID: "r", Title: "r", Schedule: later}))
	require.NoError(t, ns.SendNotification(NotificationOptions{ID: "s", Title: "s", Schedule: later}))
	assert.Len(t, ln.scheduledTimers, 4)
	calls, _ := daemon.snapshot()
	assert.Empty(t, calls)

	require.NoError(t, ns.RemoveNotification("p"))
	require.NoError(t, ns.SendNotification(NotificationOptions{ID: "q", Title: "now"}))
	require.NoError(t, ns.SendNotificationWithActions(NotificationOptions{ID: "r", Title: "now", CategoryID: "cat"}))
	assert.Len(t, ln.scheduledTimers, 1)
	require.NoError(t, ns.RemoveAllPendingNotifications())
	assert.Empty(t, ln.scheduledTimers)

	require.NoError(t, ns.SendNotificationWithActions(NotificationOptions{ID: "fires", Title: "fires", CategoryID: "cat", Schedule: &NotificationSchedule{DelaySeconds: 1}}))
	require.NoError(t, ns.SendNotification(NotificationOptions{ID: "fires2", Title: "fires2", Schedule: &NotificationSchedule{DelaySeconds: 1}}))
	// The timer is forgotten before the push completes, so wait for both.
	require.Eventually(t, func() bool {
		ln.scheduledLock.Lock()
		defer ln.scheduledLock.Unlock()
		calls, _ = daemon.snapshot()
		return len(ln.scheduledTimers) == 0 && len(calls) >= 4
	}, 5*time.Second, 20*time.Millisecond)
	require.Len(t, calls, 4)
	assert.ElementsMatch(t, []string{"fires", "fires2"}, []string{calls[2].Summary, calls[3].Summary})

	// A failing push is reported on stdout and the timer is still forgotten.
	ln.parkSchedule("bad", time.Millisecond, func() error { return errors.New("boom") })
	require.Eventually(t, func() bool {
		ln.scheduledLock.Lock()
		defer ln.scheduledLock.Unlock()
		return len(ln.scheduledTimers) == 0
	}, 5*time.Second, 5*time.Millisecond)

	require.NoError(t, ns.SendNotification(NotificationOptions{ID: "z", Title: "z", Schedule: later}))
	require.NoError(t, ns.ServiceShutdown())
	assert.Empty(t, ln.scheduledTimers)
}

func TestNotificationMethodsValidateBeforeSending(t *testing.T) {
	ns, _, _ := useService(t)
	for name, send := range map[string]func(NotificationOptions) error{
		"send": ns.SendNotification, "actions": ns.SendNotificationWithActions, "update": ns.UpdateNotification,
	} {
		assert.EqualError(t, send(NotificationOptions{}), "notification ID cannot be empty", name)
		assert.ErrorIs(t, send(NotificationOptions{ID: "i", Title: "t"}), errNoSessionBus, name)
	}
	assert.Equal(t, "github.com/wailsapp/wails/v3/services/notifications", ns.ServiceName())
	for _, f := range []func() (bool, error){ns.RequestNotificationAuthorization, ns.CheckNotificationAuthorization} {
		ok, err := f()
		assert.True(t, ok)
		assert.NoError(t, err)
	}
}

func TestScheduleDelay(t *testing.T) {
	for _, s := range []*NotificationSchedule{nil, {}, {At: 1}} {
		d, ok := scheduleDelay(s)
		assert.False(t, ok, "%+v", s)
		assert.Zero(t, d)
	}
	d, ok := scheduleDelay(&NotificationSchedule{DelaySeconds: 3, At: 1})
	assert.True(t, ok)
	assert.Equal(t, 3*time.Second, d)
	d, ok = scheduleDelay(&NotificationSchedule{At: time.Now().Add(time.Hour).Unix()})
	assert.True(t, ok)
	assert.InDelta(t, time.Hour, d, float64(5*time.Second))
}

func TestIsImagePath(t *testing.T) {
	for _, ext := range []string{".png", ".JPG", ".jpeg", ".gif", ".bmp", ".svg", ".ico", ".webp", ".tiff", ".tif"} {
		assert.True(t, isImagePath("a"+ext), ext)
	}
	for _, path := range []string{"a.txt", "png", "", "a.png.exe"} {
		assert.False(t, isImagePath(path), path)
	}
}

func TestStartupAndShutdown(t *testing.T) {
	application.New(application.Options{Name: "notify-startup"})
	t.Run("without a bus", func(t *testing.T) {
		root := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", root)
		t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+filepath.Join(root, "absent"))
		ns, ln, _ := useService(t)
		require.NoError(t, ns.ServiceStartup(context.Background(), application.ServiceOptions{}))
		assert.Nil(t, ln.conn)
		assert.ErrorIs(t, ns.SendNotification(NotificationOptions{ID: "a", Title: "a"}), errNoSessionBus)
		assert.ErrorIs(t, ns.SendNotificationWithActions(NotificationOptions{ID: "a", Title: "a"}), errNoSessionBus)
		require.NoError(t, ns.ServiceShutdown())
		assert.FileExists(t, filepath.Join(root, "notify-startup", "notification-categories.json"))
	})
	for _, actions := range []bool{true, false} {
		t.Run(fmt.Sprintf("actions=%t", actions), func(t *testing.T) {
			caps := []string{"body"}
			if actions {
				caps = append(caps, "actions")
			}
			startFakeDaemon(t, caps...)
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			ns, ln, _ := useService(t)
			require.NoError(t, ns.ServiceStartup(context.Background(), application.ServiceOptions{}))
			assert.Equal(t, actions, ln.actions)
			assert.Equal(t, "notify-startup", ln.appName)
			require.NoError(t, ns.ServiceShutdown())
		})
	}
	t.Run("unreadable categories", func(t *testing.T) {
		root := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", root)
		t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+filepath.Join(root, "absent"))
		file := filepath.Join(root, "notify-startup", "notification-categories.json")
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte("not json"), 0o600))
		ns, ln, _ := useService(t)
		require.NoError(t, ns.ServiceStartup(context.Background(), application.ServiceOptions{}))
		assert.ErrorIs(t, ns.RegisterNotificationCategory(NotificationCategory{ID: "c"}), errCategoriesUnreadable)
		assert.Contains(t, ln.categories, "c")
		assert.ErrorIs(t, ns.RemoveNotificationCategory("c"), errCategoriesUnreadable)
		require.NoError(t, ns.ServiceShutdown())
		data, err := os.ReadFile(file)
		require.NoError(t, err)
		assert.Equal(t, "not json", string(data))
	})
}

func TestNewReturnsOneService(t *testing.T) {
	// New only allocates; it does not touch the bus.
	first := New()
	assert.Same(t, first, New())
}
