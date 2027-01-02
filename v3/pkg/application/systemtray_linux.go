//go:build linux && !android && !server

/*
Portions of this code are derived from the project:
- https://github.com/fyne-io/systray
*/
package application

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
	"github.com/wailsapp/wails/v3/internal/dbus/menu"
	"github.com/wailsapp/wails/v3/internal/dbus/notifier"
	"github.com/wailsapp/wails/v3/pkg/icons"
)

const (
	itemPath = "/StatusNotifierItem"
	menuPath = "/StatusNotifierMenu"
)

type linuxSystemTray struct {
	parent *SystemTray

	id    uint
	label string
	icon  []byte
	menu  *Menu

	iconPosition   IconPosition
	isTemplateIcon bool

	quitChan  chan struct{}
	conn      *dbus.Conn
	props     *prop.Properties
	menuProps *prop.Properties

	menuVersion atomic.Uint32

	// itemMapLock guards itemMap and the per-item dbusItem.V1 maps;
	// the dbusmenu callbacks read these from the godbus worker goroutine.
	itemMapLock sync.RWMutex
	itemMap     map[int32]*systrayMenuItem

	tooltip string

	lastClickX int
	lastClickY int
}

func (s *linuxSystemTray) getScreen() (*Screen, error) {
	var result *Screen
	resolve := func() { _, _, result = getMousePosition() }
	if isOnMainThread() {
		resolve()
	} else {
		InvokeSync(resolve)
	}
	return result, nil
}

// dbusMenu is a named struct to map into generated bindings.
// It represents the layout of a menu item
type dbusMenu = struct {
	V0 int32                   // items' unique id
	V1 map[string]dbus.Variant // layout properties
	V2 []dbus.Variant          // child menu(s)
}

// systrayMenuItem is an implementation of the menuItemImpl interface
type systrayMenuItem struct {
	sysTray  *linuxSystemTray
	menuItem *MenuItem
	dbusItem *dbusMenu
}

func (s *systrayMenuItem) setBitmap(data []byte) {
	s.sysTray.itemMapLock.Lock()
	defer s.sysTray.itemMapLock.Unlock()
	s.dbusItem.V1["icon-data"] = dbus.MakeVariant(data)
	s.sysTray.itemMap[int32(s.menuItem.id)] = s
	s.sysTray.refreshLocked()
}

func (s *systrayMenuItem) setTooltip(v string) {
	s.sysTray.itemMapLock.Lock()
	defer s.sysTray.itemMapLock.Unlock()
	s.dbusItem.V1["tooltip"] = dbus.MakeVariant(v)
	s.sysTray.itemMap[int32(s.menuItem.id)] = s
	s.sysTray.refreshLocked()
}

func (s *systrayMenuItem) setLabel(v string) {
	s.sysTray.itemMapLock.Lock()
	defer s.sysTray.itemMapLock.Unlock()
	s.dbusItem.V1["label"] = dbus.MakeVariant(v)
	s.sysTray.itemMap[int32(s.menuItem.id)] = s
	s.sysTray.refreshLocked()
}

func (s *systrayMenuItem) setDisabled(disabled bool) {
	v := dbus.MakeVariant(!disabled)
	s.sysTray.itemMapLock.Lock()
	defer s.sysTray.itemMapLock.Unlock()
	if s.dbusItem.V1["enabled"] != v {
		s.dbusItem.V1["enabled"] = v
		s.sysTray.itemMap[int32(s.menuItem.id)] = s
		s.sysTray.refreshLocked()
	}
}

func (s *systrayMenuItem) destroy() {}

func (s *systrayMenuItem) setChecked(checked bool) {
	v := dbus.MakeVariant(0)
	if checked {
		v = dbus.MakeVariant(1)
	}
	s.sysTray.itemMapLock.Lock()
	defer s.sysTray.itemMapLock.Unlock()
	if s.dbusItem.V1["toggle-state"] != v {
		s.dbusItem.V1["toggle-state"] = v
		s.sysTray.itemMap[int32(s.menuItem.id)] = s
		s.sysTray.refreshLocked()
	}
}

func (s *systrayMenuItem) setAccelerator(accelerator *accelerator) {}
func (s *systrayMenuItem) setHidden(hidden bool) {
	s.sysTray.itemMapLock.Lock()
	defer s.sysTray.itemMapLock.Unlock()
	s.dbusItem.V1["visible"] = dbus.MakeVariant(!hidden)
	s.sysTray.itemMap[int32(s.menuItem.id)] = s
	s.sysTray.refreshLocked()
}

func (s *systrayMenuItem) dbus() *dbusMenu {
	item := &dbusMenu{
		V0: int32(s.menuItem.id),
		V1: map[string]dbus.Variant{},
		V2: []dbus.Variant{},
	}
	return item
}

func (s *linuxSystemTray) setIconPosition(position IconPosition) {
	s.iconPosition = position
}

func (s *linuxSystemTray) processMenu(menu *Menu, parentId int32) {
	parentItem, ok := s.itemMap[int32(parentId)]
	if !ok {
		return
	}
	parent := parentItem.dbusItem

	for _, item := range menu.items {
		menuItem := &dbusMenu{
			V0: int32(item.id),
			V1: map[string]dbus.Variant{},
			V2: []dbus.Variant{},
		}
		item.impl = &systrayMenuItem{
			sysTray:  s,
			menuItem: item,
			dbusItem: menuItem,
		}
		s.itemMap[int32(item.id)] = item.impl.(*systrayMenuItem)

		menuItem.V1["enabled"] = dbus.MakeVariant(!item.disabled)
		menuItem.V1["visible"] = dbus.MakeVariant(!item.hidden)
		if item.label != "" {
			menuItem.V1["label"] = dbus.MakeVariant(item.label)
		}
		if item.bitmap != nil {
			menuItem.V1["icon-data"] = dbus.MakeVariant(item.bitmap)
		}
		switch item.itemType {
		case checkbox:
			menuItem.V1["toggle-type"] = dbus.MakeVariant("checkmark")
			v := dbus.MakeVariant(0)
			if item.checked {
				v = dbus.MakeVariant(1)
			}
			menuItem.V1["toggle-state"] = v
		case submenu:
			menuItem.V1["children-display"] = dbus.MakeVariant("submenu")
			s.processMenu(item.submenu, int32(item.id))
		case text:
		case radio:
			menuItem.V1["toggle-type"] = dbus.MakeVariant("radio")
			v := dbus.MakeVariant(0)
			if item.checked {
				v = dbus.MakeVariant(1)
			}
			menuItem.V1["toggle-state"] = v
		case separator:
			menuItem.V1["type"] = dbus.MakeVariant("separator")
		}

		parent.V2 = append(parent.V2, dbus.MakeVariant(menuItem))
	}
}

var trayErrorLock sync.Mutex

// reportTrayError does not wait for the application's error handler: the caller
// holds itemMapLock, and the handler can call a method that takes it. The
// handler gets one tray error at a time.
func reportTrayError(message string, args ...any) {
	go func() {
		defer handlePanic()
		trayErrorLock.Lock()
		defer trayErrorLock.Unlock()
		globalApplication.error(message, args...)
	}()
}

// refreshLocked bumps the menu revision and emits the dbusmenu LayoutUpdated
// signal. The caller must hold itemMapLock for writing: this guarantees that
// (a) the (layout, revision) pair observed by GetLayout under RLock is always
// consistent — readers either see both old or both new, never mixed — and
// (b) concurrent writers serialise their emits in revision order, so the
// exported Version property never moves backwards.
func (s *linuxSystemTray) refreshLocked() {
	v := s.menuVersion.Add(1)
	if s.menuProps == nil || s.conn == nil {
		return
	}
	if err := s.menuProps.Set("com.canonical.dbusmenu", "Version",
		dbus.MakeVariant(v)); err != nil {
		reportTrayError("systray error: failed to update menu version: %w", err)
		return
	}
	if err := menu.Emit(s.conn, &menu.Dbusmenu_LayoutUpdatedSignal{
		Path: menuPath,
		Body: &menu.Dbusmenu_LayoutUpdatedSignalBody{
			Revision: v,
		},
	}); err != nil {
		reportTrayError("systray error: failed to emit layout updated signal: %w", err)
	}
}

func (s *linuxSystemTray) setMenu(menu *Menu) {
	s.itemMapLock.Lock()
	defer s.itemMapLock.Unlock()
	s.itemMap = map[int32]*systrayMenuItem{}
	s.itemMap[0] = &systrayMenuItem{
		menuItem: nil,
		dbusItem: &dbusMenu{
			V0: int32(0),
			V1: map[string]dbus.Variant{},
			V2: []dbus.Variant{},
		},
	}
	if menu != nil {
		menu.processRadioGroups()
		s.processMenu(menu, 0)
	}
	s.menu = menu
	s.publishItemIsMenuLocked()
	s.refreshLocked()
}

// refreshSystemTrayMenus rebuilds the dbusmenu layout of every tray showing
// menu. That layout is built from the Menu by setMenu, separately from the
// native menu Menu.Update rebuilds, so without this a tray never shows changes
// made with Menu.Update.
func refreshSystemTrayMenus(menu *Menu) {
	app := globalApplication
	if app == nil {
		return
	}
	InvokeSync(func() {
		app.systemTraysLock.Lock()
		var trays []*linuxSystemTray
		for _, tray := range app.systemTrays {
			if impl, ok := tray.impl.(*linuxSystemTray); ok && tray.menu == menu {
				trays = append(trays, impl)
			}
		}
		app.systemTraysLock.Unlock()
		for _, tray := range trays {
			tray.setMenu(menu)
		}
	})
}

func (s *linuxSystemTray) positionWindow(window Window, offset int) error {
	windowWidth := window.Width()
	windowHeight := window.Height()

	clickX, clickY, currentScreen, screenErr := s.resolveTrayPlacement()
	if currentScreen == nil {
		if screenErr != nil {
			return fmt.Errorf("unable to get screen information: %w", screenErr)
		}
		return fmt.Errorf("unable to get screen information")
	}

	screenX := currentScreen.X
	screenY := currentScreen.Y
	screenWidth := currentScreen.Size.Width
	screenHeight := currentScreen.Size.Height

	if isTilingWM() {
		newX := screenX + (screenWidth-windowWidth)/2
		newY := screenY + (screenHeight-windowHeight)/2
		window.SetPosition(newX, newY)
		return nil
	}

	newX, newY := trayWindowPosition(clickX, clickY, currentScreen, windowWidth, windowHeight, offset)
	window.SetPosition(newX, newY)
	return nil
}

// resolveTrayPlacement returns the click/cursor position and the screen for a
// tray window. GDK is not thread-safe and a tray click callback can run on the
// D-Bus worker goroutine, so resolve the screen on the GTK main thread.
func (s *linuxSystemTray) resolveTrayPlacement() (clickX, clickY int, currentScreen *Screen, screenErr error) {
	resolve := func() {
		// A StatusNotifierItem host reports the click position in its Activate
		// signal. Prefer the monitor containing that point: the first monitor
		// GDK lists is not necessarily the one holding the tray icon. Hosts
		// that do not report a position send (0, 0), which has always meant
		// "no click coordinates" here and takes the fallbacks below.
		clickX, clickY = s.lastClickX, s.lastClickY
		// A monitor list can be unavailable during early startup (GTK3
		// returns errScreenDisplayUnavailable); a nil list makes the lookups
		// below fail and the pointer fallback supplies the screen.
		var screens []*Screen
		screens, screenErr = getAllScreens()
		if clickX != 0 || clickY != 0 {
			currentScreen = screenAtPoint(screens, clickX, clickY)
		}

		// Without usable click coordinates, use the compositor cursor where
		// the platform exposes it (Hyprland/Sway).
		if currentScreen == nil {
			if cx, cy, ok := getCursorPositionFromCompositor(); ok {
				if screen := screenAtPoint(screens, cx, cy); screen != nil {
					clickX, clickY = cx, cy
					currentScreen = screen
				}
			}
		}

		// Finally ask the backend for the pointer position. On GTK4 (X11 or
		// Hyprland/Sway) this returns the monitor under the pointer; where no
		// pointer position exists it returns the first monitor's centre, which
		// still gives a consistent (centred) placement on that monitor.
		if currentScreen == nil {
			var pointerScreen *Screen
			clickX, clickY, pointerScreen = getMousePosition()
			currentScreen = pointerScreen
		}
	}
	if isOnMainThread() {
		resolve()
	} else {
		InvokeSync(resolve)
	}
	return clickX, clickY, currentScreen, screenErr
}

// trayWindowPosition places a tray window beside (clickX, clickY), clamped to
// screen. The y position depends on which fifth of the screen the click is in.
func trayWindowPosition(clickX, clickY int, screen *Screen, windowWidth, windowHeight, offset int) (int, int) {
	screenX := screen.X
	screenY := screen.Y
	screenWidth := screen.Size.Width
	screenHeight := screen.Size.Height

	newX := clickX - (windowWidth / 2)
	if newX < screenX {
		newX = screenX
	}
	if newX+windowWidth > screenX+screenWidth {
		newX = screenX + screenWidth - windowWidth
	}

	relativeY := clickY - screenY
	if relativeY < 0 {
		relativeY = 0
	}
	if relativeY >= screenHeight {
		relativeY = screenHeight - 1
	}
	topThreshold := screenHeight / 5
	bottomThreshold := screenHeight * 4 / 5

	var newY int
	if relativeY < topThreshold {
		newY = clickY + offset
	} else if relativeY > bottomThreshold {
		newY = clickY - windowHeight - offset
	} else {
		newY = clickY - (windowHeight / 2)
	}

	if newY < screenY {
		newY = screenY
	}
	if newY+windowHeight > screenY+screenHeight {
		newY = screenY + screenHeight - windowHeight
	}

	return newX, newY
}

func (s *linuxSystemTray) bounds() (*Rect, error) {

	// Best effort guess at the screen bounds

	return &Rect{}, nil

}

func (s *linuxSystemTray) run() {
	conn, err := dbus.SessionBus()
	if err != nil {
		globalApplication.error("systray error: failed to connect to DBus: %w\n", err)
		return
	}
	err = notifier.ExportStatusNotifierItem(conn, itemPath, s)
	if err != nil {
		globalApplication.error("systray error: failed to export status notifier item: %w\n", err)
	}

	err = menu.ExportDbusmenu(conn, menuPath, s)
	if err != nil {
		globalApplication.error("systray error: failed to export status notifier menu: %w", err)
		return
	}

	name := fmt.Sprintf("org.kde.StatusNotifierItem-%d-1", os.Getpid()) // register id 1 for this process
	_, err = conn.RequestName(name, dbus.NameFlagDoNotQueue)
	if err != nil {
		globalApplication.error("systray error: failed to request name: %w", err)
		// it's not critical error: continue
	}
	props, err := prop.Export(conn, itemPath, s.createPropSpec())
	if err != nil {
		globalApplication.error("systray error: failed to export notifier item properties to bus: %w", err)
		return
	}
	menuProps, err := prop.Export(conn, menuPath, s.createMenuPropSpec())
	if err != nil {
		globalApplication.error("systray error: failed to export notifier menu properties to bus: %w", err)
		return
	}

	// Publish the dbus handles under the same lock that refreshLocked reads
	// them under, so a setter racing with the run()-side wiring never
	// observes a half-initialised pair.
	s.itemMapLock.Lock()
	s.conn = conn
	s.props = props
	s.menuProps = menuProps
	s.itemMapLock.Unlock()

	node := introspect.Node{
		Name: itemPath,
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			prop.IntrospectData,
			notifier.IntrospectDataStatusNotifierItem,
		},
	}
	err = conn.Export(introspect.NewIntrospectable(&node), itemPath, "org.freedesktop.DBus.Introspectable")
	if err != nil {
		globalApplication.error("systray error: failed to export node introspection: %w", err)
		return
	}
	menuNode := introspect.Node{
		Name: menuPath,
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			prop.IntrospectData,
			menu.IntrospectDataDbusmenu,
		},
	}
	err = conn.Export(introspect.NewIntrospectable(&menuNode), menuPath,
		"org.freedesktop.DBus.Introspectable")
	if err != nil {
		globalApplication.error("systray error: failed to export menu node introspection: %w", err)
		return
	}
	s.setLabel(s.label)
	go func() {
		defer handlePanic()
		s.register()

		if err := conn.AddMatchSignal(
			dbus.WithMatchObjectPath("/org/freedesktop/DBus"),
			dbus.WithMatchInterface("org.freedesktop.DBus"),
			dbus.WithMatchSender("org.freedesktop.DBus"),
			dbus.WithMatchMember("NameOwnerChanged"),
			dbus.WithMatchArg(0, "org.kde.StatusNotifierWatcher"),
		); err != nil {
			globalApplication.error("systray error: failed to register signal matching: %w", err)
			return
		}

		sc := make(chan *dbus.Signal, 10)
		conn.Signal(sc)

		for {
			select {
			case sig := <-sc:
				if sig == nil {
					return // We get a nil signal when closing the window.
				}
				// conn.Signal delivers all signals on this connection, not only the
				// NameOwnerChanged match we added. Other signals (e.g. from
				// org.freedesktop.Notifications) can have fewer body elements, so
				// indexing without the guard below causes an out-of-range panic.
				if sig.Name != "org.freedesktop.DBus.NameOwnerChanged" || len(sig.Body) < 3 {
					continue
				}
				// sig.Body has the args, which are [name old_owner new_owner]
				name, ok := sig.Body[0].(string)
				if !ok || name != "org.kde.StatusNotifierWatcher" {
					continue
				}
				newOwner, ok := sig.Body[2].(string)
				if !ok {
					continue
				}
				if newOwner != "" {
					s.register()
				}

			case <-s.quitChan:
				return
			}
		}
	}()

	if s.parent.label != "" {
		s.setLabel(s.parent.label)
	}

	if s.parent.tooltip != "" {
		s.setTooltip(s.parent.tooltip)
	}
	s.setMenu(s.menu)
}

func (s *linuxSystemTray) setTooltip(text string) {
	s.tooltip = text
	s.updateToolTip()
}

// updateToolTip republishes the ToolTip property. Its title is the item's name
// and its description is what SetTooltip was given, which is the line a desktop
// shows under the name on hover. The property is declared with prop.EmitTrue,
// so setting it is what tells the host to re-read it.
func (s *linuxSystemTray) updateToolTip() {
	if s.props == nil {
		return
	}

	if err := s.props.Set("org.kde.StatusNotifierItem", "ToolTip",
		dbus.MakeVariant(tooltip{V2: s.label, V3: s.tooltip})); err != nil {
		globalApplication.error("systray error: failed to set ToolTip prop: %w", err)
	}
}

func (s *linuxSystemTray) setIcon(icon []byte) {

	s.icon = icon

	iconPx, err := iconToPX(icon)
	if err != nil {
		globalApplication.error("systray error: failed to convert icon to PX: %w", err)
		return
	}
	s.props.SetMust("org.kde.StatusNotifierItem", "IconPixmap", []PX{iconPx})

	if s.conn == nil {
		return
	}

	err = notifier.Emit(s.conn, &notifier.StatusNotifierItem_NewIconSignal{
		Path: itemPath,
		Body: &notifier.StatusNotifierItem_NewIconSignalBody{},
	})
	if err != nil {
		globalApplication.error("systray error: failed to emit new icon signal: %w", err)
		return
	}
}

func (s *linuxSystemTray) setDarkModeIcon(icon []byte) {
	s.setIcon(icon)
}

func (s *linuxSystemTray) setTemplateIcon(icon []byte) {
	s.icon = icon
	s.isTemplateIcon = true
	s.setIcon(icon)
}

func newSystemTrayImpl(s *SystemTray) systemTrayImpl {
	label := s.label
	if label == "" {
		label = "Wails"
	}

	impl := &linuxSystemTray{
		parent:         s,
		id:             s.id,
		label:          label,
		icon:           s.icon,
		menu:           s.menu,
		iconPosition:   s.iconPosition,
		isTemplateIcon: s.isTemplateIcon,
		quitChan:       make(chan struct{}),
	}
	impl.menuVersion.Store(1)
	return impl
}

func (s *linuxSystemTray) openMenu() {
	// FIXME: Emit com.canonical to open?
	globalApplication.info("systray error: openMenu not implemented on Linux")
}

func (s *linuxSystemTray) setLabel(label string) {
	s.label = label

	if err := s.props.Set("org.kde.StatusNotifierItem", "Title", dbus.MakeVariant(label)); err != nil {
		globalApplication.error("systray error: failed to set Title prop: %w", err)
		return
	}

	// The tooltip repeats the name as its title, so it follows the label.
	s.updateToolTip()

	if s.conn == nil {
		return
	}

	if err := notifier.Emit(s.conn, &notifier.StatusNotifierItem_NewTitleSignal{
		Path: itemPath,
		Body: &notifier.StatusNotifierItem_NewTitleSignalBody{},
	}); err != nil {
		globalApplication.error("systray error: failed to emit new title signal: %w", err)
		return
	}
}

func (s *linuxSystemTray) destroy() {
	// Under the lock, so ItemIsMenu is not published after this returns.
	s.itemMapLock.Lock()
	defer s.itemMapLock.Unlock()
	close(s.quitChan)
}

func (s *linuxSystemTray) createMenuPropSpec() map[string]map[string]*prop.Prop {
	return map[string]map[string]*prop.Prop{
		"com.canonical.dbusmenu": {
			// update version each time we change something
			"Version": {
				Value:    s.menuVersion.Load(),
				Writable: true,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
			"TextDirection": {
				Value:    "ltr",
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
			"Status": {
				Value:    "normal",
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
			"IconThemePath": {
				Value:    []string{},
				Writable: false,
				Emit:     prop.EmitTrue,
				Callback: nil,
			},
		},
	}
}

func (s *linuxSystemTray) createPropSpec() map[string]map[string]*prop.Prop {
	props := map[string]*prop.Prop{
		"Status": {
			Value:    "Active", // Passive, Active or NeedsAttention
			Writable: false,
			Emit:     prop.EmitTrue,
			Callback: nil,
		},
		"Title": {
			Value:    s.label,
			Writable: true,
			Emit:     prop.EmitTrue,
			Callback: nil,
		},
		"Id": {
			Value:    s.label,
			Writable: false,
			Emit:     prop.EmitTrue,
			Callback: nil,
		},
		"Category": {
			Value:    "ApplicationStatus",
			Writable: false,
			Emit:     prop.EmitTrue,
			Callback: nil,
		},
		"IconData": {
			Value:    "",
			Writable: false,
			Emit:     prop.EmitTrue,
			Callback: nil,
		},

		"IconName": {
			Value:    "",
			Writable: false,
			Emit:     prop.EmitTrue,
			Callback: nil,
		},
		"IconThemePath": {
			Value:    "",
			Writable: false,
			Emit:     prop.EmitTrue,
			Callback: nil,
		},
		"ItemIsMenu": {
			Value:    s.itemIsMenu(),
			Writable: false,
			Emit:     prop.EmitTrue,
			Callback: nil,
		},
		"ToolTip": {
			Value:    tooltip{V2: s.label},
			Writable: true,
			Emit:     prop.EmitTrue,
			Callback: nil,
		},
	}

	if s.icon == nil {
		s.icon = icons.WailsLogoWhiteTransparent
	}
	if iconPx, err := iconToPX(s.icon); err == nil {
		props["IconPixmap"] = &prop.Prop{
			Value:    []PX{iconPx},
			Writable: true,
			Emit:     prop.EmitTrue,
			Callback: nil,
		}
	}

	// The dbusmenu object is exported at menuPath whether or not a menu is set yet. A tray created after
	// the app runs registers before SetMenu, and hosts such as GNOME's AppIndicator extension drop an
	// item whose Menu property is missing.
	props["Menu"] = &prop.Prop{
		Value:    dbus.ObjectPath(menuPath),
		Writable: true,
		Emit:     prop.EmitTrue,
		Callback: nil,
	}

	return map[string]map[string]*prop.Prop{
		"org.kde.StatusNotifierItem": props,
	}
}

// itemIsMenu tells the host to open the menu on a primary click. This is
// true only when there is a menu and no click handler, so Activate has
// nothing to do.
func (s *linuxSystemTray) itemIsMenu() bool {
	return s.menu != nil && s.parent != nil && s.parent.currentClickHandler() == nil
}

// publishItemIsMenuLocked tells the host when a menu or a click handler is
// set or removed. The property is read-only for the host, and Set honours that
// for this process too, so it takes SetMust. That panics if the signal cannot be
// sent, which must not end the application. The caller holds itemMapLock.
func (s *linuxSystemTray) publishItemIsMenuLocked() {
	if s.props == nil || s.conn == nil || !s.conn.Connected() {
		return
	}
	select {
	case <-s.quitChan: // destroyed: a new tray can use the same path now
		return
	default:
	}
	defer func() {
		if err := recover(); err != nil {
			reportTrayError("systray error: failed to update ItemIsMenu: %v", err)
		}
	}()
	s.props.SetMust("org.kde.StatusNotifierItem", "ItemIsMenu", s.itemIsMenu())
}

// clickHandlerChanged is called by OnClick.
func (s *linuxSystemTray) clickHandlerChanged() {
	s.itemMapLock.Lock()
	defer s.itemMapLock.Unlock()
	s.publishItemIsMenuLocked()
}

func (s *linuxSystemTray) register() bool {
	obj := s.conn.Object("org.kde.StatusNotifierWatcher", "/StatusNotifierWatcher")
	call := obj.Call("org.kde.StatusNotifierWatcher.RegisterStatusNotifierItem", 0, itemPath)
	if call.Err != nil {
		globalApplication.error("systray error: failed to register: %w", call.Err)
		return false
	}

	return true
}

type PX struct {
	W, H int
	Pix  []byte
}

func iconToPX(icon []byte) (PX, error) {
	img, err := pngToImage(icon)
	if err != nil {
		return PX{}, err
	}
	w, h, bytes := ToARGB(img)
	return PX{
		W:   w,
		H:   h,
		Pix: bytes,
	}, nil
}

// AboutToShow is an implementation of the com.canonical.dbusmenu.AboutToShow method.
func (s *linuxSystemTray) AboutToShow(id int32) (needUpdate bool, err *dbus.Error) {
	return
}

// AboutToShowGroup is an implementation of the com.canonical.dbusmenu.AboutToShowGroup method.
func (s *linuxSystemTray) AboutToShowGroup(ids []int32) (updatesNeeded []int32, idErrors []int32, err *dbus.Error) {
	return
}

// GetProperty is an implementation of the com.canonical.dbusmenu.GetProperty method.
func (s *linuxSystemTray) GetProperty(id int32, name string) (value dbus.Variant, err *dbus.Error) {
	s.itemMapLock.RLock()
	defer s.itemMapLock.RUnlock()
	if item, ok := s.itemMap[id]; ok {
		if p, ok := item.dbusItem.V1[name]; ok {
			return p, nil
		}
	}
	return
}

func (s *linuxSystemTray) Event(id int32, eventID string, data dbus.Variant, timestamp uint32) (err *dbus.Error) {
	globalApplication.debug("systray Event called", "id", id, "eventID", eventID, "lastClick", fmt.Sprintf("(%d,%d)", s.lastClickX, s.lastClickY))
	switch eventID {
	case "clicked":
		s.itemMapLock.RLock()
		item, ok := s.itemMap[id]
		s.itemMapLock.RUnlock()
		if ok {
			gtkDispatch(item.menuItem.handleClick)
		}
	case "opened":
		// Not the click handler: "opened" says the host is about to show the
		// context menu. With a click handler ItemIsMenu is false, so
		// a primary click arrives as Activate and is handled there — firing the
		// click handler here as well makes every right-click do whatever a
		// left-click does, on top of opening the menu.
		if s.parent.onMenuOpen != nil {
			s.parent.onMenuOpen()
		}
	case "closed":
		if s.parent.onMenuClose != nil {
			s.parent.onMenuClose()
		}
	}
	return
}

// EventGroup is an implementation of the com.canonical.dbusmenu.EventGroup method.
func (s *linuxSystemTray) EventGroup(events []struct {
	V0 int32
	V1 string
	V2 dbus.Variant
	V3 uint32
}) (idErrors []int32, err *dbus.Error) {
	for _, event := range events {
		fmt.Printf("EventGroup: %v, %v, %v, %v\n", event.V0, event.V1, event.V2, event.V3)
		if event.V1 == "clicked" {
			s.itemMapLock.RLock()
			item, ok := s.itemMap[event.V0]
			s.itemMapLock.RUnlock()
			if ok {
				gtkDispatch(item.menuItem.handleClick)
			}
		}
	}
	return
}

// GetGroupProperties is an implementation of the com.canonical.dbusmenu.GetGroupProperties method.
func (s *linuxSystemTray) GetGroupProperties(ids []int32, propertyNames []string) (properties []struct {
	V0 int32
	V1 map[string]dbus.Variant
}, err *dbus.Error) {
	s.itemMapLock.RLock()
	defer s.itemMapLock.RUnlock()
	for _, id := range ids {
		if m, ok := s.itemMap[id]; ok {
			p := struct {
				V0 int32
				V1 map[string]dbus.Variant
			}{
				V0: m.dbusItem.V0,
				V1: make(map[string]dbus.Variant, len(m.dbusItem.V1)),
			}
			for k, v := range m.dbusItem.V1 {
				p.V1[k] = v
			}
			properties = append(properties, p)
		}
	}
	return properties, nil
}

// GetLayout is an implementation of the com.canonical.dbusmenu.GetLayout method.
//
// The returned dbusMenu must not share its V1 map or V2 slice with the live
// itemMap: godbus serialises the value through reflection on its own worker
// goroutine after we have already released the lock, and a concurrent setter
// would otherwise race that iteration. cloneDbusMenu walks the subtree under
// the read lock and returns a fresh, self-contained copy.
func (s *linuxSystemTray) GetLayout(parentID int32, recursionDepth int32, propertyNames []string) (revision uint32, layout dbusMenu, err *dbus.Error) {
	s.itemMapLock.RLock()
	defer s.itemMapLock.RUnlock()
	if m, ok := s.itemMap[parentID]; ok {
		return s.menuVersion.Load(), cloneDbusMenu(m.dbusItem), nil
	}

	return
}

// cloneDbusMenu deep-copies a dbusMenu subtree so the returned value shares no
// maps or slices with the live menu. V2 entries that wrap a *dbusMenu are
// recursively cloned and re-wrapped; any other variants (none today, but let's
// be defensive) are passed through.
func cloneDbusMenu(src *dbusMenu) dbusMenu {
	out := dbusMenu{
		V0: src.V0,
		V1: make(map[string]dbus.Variant, len(src.V1)),
		V2: make([]dbus.Variant, 0, len(src.V2)),
	}
	for k, v := range src.V1 {
		out.V1[k] = v
	}
	for _, child := range src.V2 {
		if cm, ok := child.Value().(*dbusMenu); ok {
			childCopy := cloneDbusMenu(cm)
			out.V2 = append(out.V2, dbus.MakeVariant(&childCopy))
		} else {
			out.V2 = append(out.V2, child)
		}
	}
	return out
}

func (s *linuxSystemTray) Activate(x int32, y int32) (err *dbus.Error) {
	s.lastClickX = int(x)
	s.lastClickY = int(y)
	globalApplication.debug("systray Activate called", "x", x, "y", y)
	if handler := s.parent.currentClickHandler(); handler != nil {
		handler()
	}
	return
}

func (s *linuxSystemTray) ContextMenu(x int32, y int32) (err *dbus.Error) {
	s.lastClickX = int(x)
	s.lastClickY = int(y)
	return nil
}

func (s *linuxSystemTray) Scroll(delta int32, orientation string) (err *dbus.Error) {
	return
}

func (s *linuxSystemTray) SecondaryActivate(x int32, y int32) (err *dbus.Error) {
	s.lastClickX = int(x)
	s.lastClickY = int(y)
	if s.parent.rightClickHandler != nil {
		s.parent.rightClickHandler()
		return
	}
	s.itemMapLock.RLock()
	hasMenu := s.menu != nil
	s.itemMapLock.RUnlock()
	if hasMenu {
		s.parent.OpenMenu()
	}
	return
}

// Show is a no-op for Linux
func (s *linuxSystemTray) Show() {
	// No-op
}

// Hide is a no-op for Linux
func (s *linuxSystemTray) Hide() {
	// No-op
}

// tooltip is our data for a tooltip property.
// Param names need to match the generated code...
type tooltip = struct {
	V0 string // name
	V1 []PX   // icons
	V2 string // title
	V3 string // description
}
