//go:build linux && !android && !gtk3 && !server

package application

import (
	"bytes"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

type systrayUpdateTestApp struct{ platformApp }

func (*systrayUpdateTestApp) isOnMainThread() bool { return true }

// A tray's dbusmenu layout is built from the Menu by setMenu, so Menu.Update
// must rebuild it as well or the tray keeps showing the first menu forever.
func TestLinuxSystemTrayMenuUpdate(t *testing.T) {
	prev := globalApplication
	globalApplication = &App{
		impl:        &systrayUpdateTestApp{},
		running:     true,
		systemTrays: map[uint]*SystemTray{},
	}
	t.Cleanup(func() { globalApplication = prev })

	menu := NewMenu()
	menu.Add("First")
	tray := &SystemTray{id: 1, menu: menu}
	impl := &linuxSystemTray{parent: tray}
	impl.menuVersion.Store(1)
	tray.impl = impl
	globalApplication.systemTrays[tray.id] = tray
	impl.setMenu(menu)
	revision := impl.menuVersion.Load()

	menu.Clear()
	added := menu.Add("Second")
	menu.Update()

	if _, ok := impl.itemMap[int32(added.id)]; !ok {
		t.Fatalf("tray itemMap %v lacks item %d added before Menu.Update", trayItemIDs(impl), added.id)
	}
	if got := impl.menuVersion.Load(); got <= revision {
		t.Fatalf("menu revision stayed at %d after Menu.Update", got)
	}
	// Item setters must reach the tray, not the native menu Update also built.
	if _, ok := added.impl.(*systrayMenuItem); !ok {
		t.Fatalf("added item impl is %T, want *systrayMenuItem", added.impl)
	}
}

func trayItemIDs(s *linuxSystemTray) []int32 {
	ids := make([]int32, 0, len(s.itemMap))
	for id := range s.itemMap {
		ids = append(ids, id)
	}
	return ids
}

type failingConn struct {
	net.Conn
	fail atomic.Bool
}

func (c *failingConn) Write(b []byte) (int, error) {
	if c.fail.Load() {
		return 0, errors.New("write failed")
	}
	return c.Conn.Write(b)
}

// A click opens the menu only while there is a menu and no click handler. The
// host must see each change, also after the tray is shown.
func TestLinuxSystemTrayItemIsMenuFollowsMenuAndHandler(t *testing.T) {
	prev := globalApplication
	tray := &SystemTray{}
	reported := make(chan error, 10)
	var once sync.Once
	globalApplication = &App{impl: &systrayUpdateTestApp{}, running: true,
		options: Options{ErrorHandler: func(err error) {
			// A handler may use the tray.
			once.Do(func() { tray.SetMenu(nil) })
			reported <- err
		}}}
	t.Cleanup(func() { globalApplication = prev })

	// No bus is needed: the property is read from the tray's own object.
	ours, theirs := net.Pipe()
	go func() { _, _ = io.Copy(io.Discard, theirs) }()
	transport := &failingConn{Conn: ours}
	signals := 0
	conn, err := dbus.NewConn(transport, dbus.WithOutgoingInterceptor(func(*dbus.Message) { signals++ }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close(); theirs.Close() })

	impl := &linuxSystemTray{parent: tray, conn: conn, quitChan: make(chan struct{})}
	tray.impl = impl
	if impl.props, err = prop.Export(conn, itemPath, impl.createPropSpec()); err != nil {
		t.Fatal(err)
	}
	check := func(after string, want bool) {
		t.Helper()
		got, err := impl.props.Get("org.kde.StatusNotifierItem", "ItemIsMenu")
		if err != nil || got.Value() != want {
			t.Errorf("after %s: ItemIsMenu = %v, %v; want %v", after, got, err, want)
		}
	}
	check("start", false)
	impl.setMenu(NewMenu())
	check("setMenu", true)
	tray.OnClick(func() {})
	check("OnClick", false)
	tray.OnClick(nil)
	check("OnClick(nil)", true)
	impl.setMenu(nil)
	check("setMenu(nil)", false)

	// A destroyed tray says nothing more: a new one can use its path.
	sent := signals
	impl.destroy()
	impl.setMenu(NewMenu())
	if signals != sent {
		t.Errorf("a destroyed tray sent %d signals", signals-sent)
	}
	check("destroy", false)
	impl.quitChan = make(chan struct{})

	// A signal that cannot be sent is reported, and does not panic.
	if len(reported) != 0 {
		t.Fatalf("error before the failure: %v", <-reported)
	}
	transport.fail.Store(true)
	tray.OnClick(nil)
	for range 2 { // the second one comes from SetMenu in the handler
		select {
		case <-reported:
		case <-time.After(10 * time.Second):
			t.Fatal("the failed signal was not reported")
		}
	}

	// A closed connection must not panic.
	conn.Close()
	impl.setMenu(NewMenu())
	tray.OnClick(func() {})
}

// A tray whose item never reached the session bus (run() returned early
// because there is no D-Bus session bus, so props stayed nil) still has to
// accept icon and label updates instead of panicking on a nil props.
func TestLinuxSystemTrayUpdatesWithoutBus(t *testing.T) {
	prev := globalApplication
	globalApplication = &App{
		impl:        &systrayUpdateTestApp{},
		running:     true,
		systemTrays: map[uint]*SystemTray{},
	}
	t.Cleanup(func() { globalApplication = prev })

	tray := &SystemTray{id: 1}
	impl := &linuxSystemTray{parent: tray}
	impl.menuVersion.Store(1)
	tray.impl = impl

	icon := []byte{0x89, 'P', 'N', 'G'}
	impl.setIcon(icon)
	impl.setLabel("Renamed")
	impl.setTooltip("Tip")

	if !bytes.Equal(impl.icon, icon) {
		t.Errorf("icon = %v, want %v", impl.icon, icon)
	}
	if impl.label != "Renamed" {
		t.Errorf("label = %q, want %q", impl.label, "Renamed")
	}
}
