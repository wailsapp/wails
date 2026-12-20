//go:build linux && !android && !gtk3 && !server

package application

import (
	"testing"
	"time"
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

// Each tray has its own connection, so a second Run must end the first one.
func TestLinuxSystemTrayRunAgainEndsThePreviousIcon(t *testing.T) {
	tray := &SystemTray{}
	first := newSystemTrayImpl(tray).(*linuxSystemTray)
	tray.impl = first
	second := newSystemTrayImpl(tray).(*linuxSystemTray)
	select {
	case <-first.quitChan:
	default:
		t.Error("the first icon was not destroyed")
	}
	select {
	case <-second.quitChan:
		t.Error("the new icon was destroyed")
	default:
	}
}

// systrayQueueTestApp runs main thread functions only when the test says so.
type systrayQueueTestApp struct {
	platformApp
	queue chan uint
}

func (*systrayQueueTestApp) isOnMainThread() bool { return false }

func (a *systrayQueueTestApp) dispatchOnMainThread(id uint) { a.queue <- id }

// Of two Run calls at the same time, one must replace the icon of the other.
func TestLinuxSystemTrayOverlappingRunsLeaveOneIcon(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/nonexistent") // no real icon
	prev := globalApplication
	t.Cleanup(func() { globalApplication = prev })
	app := &systrayQueueTestApp{queue: make(chan uint, 2)}
	globalApplication = &App{impl: app, running: true, options: Options{ErrorHandler: func(error) {}}}

	tray := &SystemTray{id: 1}
	done := make(chan struct{}, 2)
	for range 2 {
		go func() { tray.Run(); done <- struct{}{} }()
	}
	var ids []uint
	for range 2 {
		select {
		case id := <-app.queue:
			ids = append(ids, id)
		case <-time.After(5 * time.Second):
			t.Fatal("Run did not reach the main thread")
		}
	}
	var icons []*linuxSystemTray
	for _, id := range ids {
		executeOnMainThread(id)
		<-done
		icons = append(icons, tray.impl.(*linuxSystemTray))
	}
	if icons[0] == icons[1] {
		t.Fatal("the second Run made no icon of its own")
	}
	select {
	case <-icons[0].quitChan:
	default:
		t.Error("the first icon stays on the panel")
	}
	select {
	case <-icons[1].quitChan:
		t.Error("the second icon was destroyed")
	default:
	}
}
