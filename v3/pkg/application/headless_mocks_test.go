//go:build !ios && !android

package application

// Recording mocks for every platform interface. Each call is appended to the
// harness recorder, and the mocks keep enough state to answer queries the way a
// real platform would.

import (
	"fmt"
	"sync"
	"unsafe"
)

// installMockOverrides routes the construction of every platform object to the
// mocks below. The harness restores the previous overrides on cleanup.
func installMockOverrides(rec *recorder, plat *mockPlatformApp) {
	platformOverrides.app = func(*App) platformApp { return plat }
	platformOverrides.window = func(w *WebviewWindow) webviewWindowImpl { return newMockWindow(rec, w) }
	platformOverrides.menu = func(m *Menu) menuImpl { return &mockMenu{rec: rec, menu: m} }
	platformOverrides.systemTray = func(s *SystemTray) systemTrayImpl {
		return &mockSystemTray{rec: rec, id: s.id}
	}
	platformOverrides.messageDialog = func(d *MessageDialog) messageDialogImpl {
		return &mockMessageDialog{plat: plat, dialog: d}
	}
	platformOverrides.openFileDialog = func(d *OpenFileDialogStruct) openFileDialogImpl {
		return &mockOpenFileDialog{plat: plat, dialog: d}
	}
	platformOverrides.saveFileDialog = func(d *SaveFileDialogStruct) saveFileDialogImpl {
		return &mockSaveFileDialog{plat: plat, dialog: d}
	}
}

// MockWindowState is the native window state a MockWindow maintains. Tests may
// set it to simulate the user or the platform changing the window.
type MockWindowState struct {
	Title, URL, HTML          string
	X, Y                      int
	Width, Height             int
	MinWidth, MinHeight       int
	MaxWidth, MaxHeight       int
	Zoom                      float64
	Visible, Focused          bool
	Minimised, Maximised      bool
	Fullscreen, Frameless     bool
	AlwaysOnTop, Resizable    bool
	Enabled, ContentProtected bool
	IgnoreMouseEvents         bool
	Destroyed                 bool
}

// MockWindow implements webviewWindowImpl without a native window.
type MockWindow struct {
	rec    *recorder
	name   string
	parent *WebviewWindow

	mu    sync.Mutex
	State MockWindowState

	// Screen is returned by getScreen. Errors are returned by the methods that
	// can fail.
	Screen         *Screen
	BorderSizes    *LRTB
	ScreenErr      error
	DragErr        error
	ResizeErr      error
	PrintErr       error
	ContextMenus   []*ContextMenuData
	NonClientAreas []nonClientHitTestRegion
}

var _ webviewWindowImpl = (*MockWindow)(nil)

func newMockWindow(rec *recorder, w *WebviewWindow) *MockWindow {
	options := w.options
	zoom := options.Zoom
	if zoom == 0 {
		zoom = 1
	}
	return &MockWindow{
		rec:    rec,
		parent: w,
		name:   "window:" + w.Name(),
		State: MockWindowState{
			Title: options.Title, URL: options.URL, HTML: options.HTML,
			X: options.X, Y: options.Y,
			Width: options.Width, Height: options.Height,
			MinWidth: options.MinWidth, MinHeight: options.MinHeight,
			MaxWidth: options.MaxWidth, MaxHeight: options.MaxHeight,
			Zoom:              zoom,
			Fullscreen:        options.StartState == WindowStateFullscreen,
			Maximised:         options.StartState == WindowStateMaximised,
			Minimised:         options.StartState == WindowStateMinimised,
			IgnoreMouseEvents: options.IgnoreMouseEvents,
			ContentProtected:  options.ContentProtectionEnabled,
			Visible:           !options.Hidden,
			Frameless:         options.Frameless,
			AlwaysOnTop:       options.AlwaysOnTop,
			Resizable:         !options.DisableResize,
			Enabled:           true,
		},
		Screen:      mockScreen(),
		BorderSizes: &LRTB{},
	}
}

func mockScreen() *Screen {
	return &Screen{
		ID:          "mock-screen",
		Name:        "Mock Screen",
		ScaleFactor: 1,
		IsPrimary:   true,
		Size:        Size{Width: 1920, Height: 1080},
		Bounds:      Rect{Width: 1920, Height: 1080},
		WorkArea:    Rect{Width: 1920, Height: 1040},

		PhysicalBounds:   Rect{Width: 1920, Height: 1080},
		PhysicalWorkArea: Rect{Width: 1920, Height: 1040},
	}
}

// Snapshot returns a copy of the current state.
func (m *MockWindow) Snapshot() MockWindowState {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.State
}

// Update changes the state under the lock.
func (m *MockWindow) Update(change func(*MockWindowState)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	change(&m.State)
}

func (m *MockWindow) do(method string, change func(*MockWindowState), args ...any) {
	m.rec.record(m.name, method, args...)
	if change != nil {
		m.Update(change)
	}
}

func (m *MockWindow) setTitle(title string) {
	m.do("setTitle", func(s *MockWindowState) { s.Title = title }, title)
}

func (m *MockWindow) setSize(width, height int) {
	m.do("setSize", func(s *MockWindowState) { s.Width, s.Height = width, height }, width, height)
}

func (m *MockWindow) setAlwaysOnTop(alwaysOnTop bool) {
	m.do("setAlwaysOnTop", func(s *MockWindowState) { s.AlwaysOnTop = alwaysOnTop }, alwaysOnTop)
}

func (m *MockWindow) setURL(url string) {
	m.do("setURL", func(s *MockWindowState) { s.URL = url }, url)
}

func (m *MockWindow) setResizable(resizable bool) {
	m.do("setResizable", func(s *MockWindowState) { s.Resizable = resizable }, resizable)
}

func (m *MockWindow) setMinSize(width, height int) {
	m.do("setMinSize", func(s *MockWindowState) { s.MinWidth, s.MinHeight = width, height }, width, height)
}

func (m *MockWindow) setMaxSize(width, height int) {
	m.do("setMaxSize", func(s *MockWindowState) { s.MaxWidth, s.MaxHeight = width, height }, width, height)
}

func (m *MockWindow) execJS(js string) { m.do("execJS", nil, js) }

func (m *MockWindow) setBackgroundColour(color RGBA) { m.do("setBackgroundColour", nil, color) }

func (m *MockWindow) run() { m.do("run", nil) }

func (m *MockWindow) center() { m.do("center", nil) }

func (m *MockWindow) size() (int, int) {
	s := m.Snapshot()
	return s.Width, s.Height
}

func (m *MockWindow) width() int {
	s := m.Snapshot()
	return s.Width
}

func (m *MockWindow) height() int {
	s := m.Snapshot()
	return s.Height
}

func (m *MockWindow) destroy() { m.do("destroy", func(s *MockWindowState) { s.Destroyed = true }) }

func (m *MockWindow) reload() { m.do("reload", nil) }

func (m *MockWindow) forceReload() { m.do("forceReload", nil) }

func (m *MockWindow) openDevTools() { m.do("openDevTools", nil) }

func (m *MockWindow) zoomReset() { m.do("zoomReset", func(s *MockWindowState) { s.Zoom = 1 }) }

func (m *MockWindow) zoomIn() { m.do("zoomIn", func(s *MockWindowState) { s.Zoom += 0.1 }) }

func (m *MockWindow) zoomOut() { m.do("zoomOut", func(s *MockWindowState) { s.Zoom -= 0.1 }) }

func (m *MockWindow) getZoom() float64 {
	s := m.Snapshot()
	return s.Zoom
}

func (m *MockWindow) setZoom(zoom float64) {
	m.do("setZoom", func(s *MockWindowState) { s.Zoom = zoom }, zoom)
}

func (m *MockWindow) close() { m.do("close", func(s *MockWindowState) { s.Destroyed = true }) }

func (m *MockWindow) zoom() { m.do("zoom", nil) }

func (m *MockWindow) setHTML(html string) {
	m.do("setHTML", func(s *MockWindowState) { s.HTML = html }, html)
}

func (m *MockWindow) on(eventID uint) { m.do("on", nil, eventID) }

func (m *MockWindow) minimise() { m.do("minimise", func(s *MockWindowState) { s.Minimised = true }) }

func (m *MockWindow) unminimise() {
	m.do("unminimise", func(s *MockWindowState) { s.Minimised = false })
}

func (m *MockWindow) maximise() { m.do("maximise", func(s *MockWindowState) { s.Maximised = true }) }

func (m *MockWindow) unmaximise() {
	m.do("unmaximise", func(s *MockWindowState) { s.Maximised = false })
}

func (m *MockWindow) fullscreen() {
	m.do("fullscreen", func(s *MockWindowState) { s.Fullscreen = true })
}

func (m *MockWindow) unfullscreen() {
	m.do("unfullscreen", func(s *MockWindowState) { s.Fullscreen = false })
}

func (m *MockWindow) isMinimised() bool {
	s := m.Snapshot()
	return s.Minimised
}

func (m *MockWindow) isMaximised() bool {
	s := m.Snapshot()
	return s.Maximised
}

func (m *MockWindow) isFullscreen() bool {
	s := m.Snapshot()
	return s.Fullscreen
}

func (m *MockWindow) isNormal() bool {
	s := m.Snapshot()
	return !s.Minimised && !s.Maximised && !s.Fullscreen
}

func (m *MockWindow) isVisible() bool {
	s := m.Snapshot()
	return s.Visible
}

func (m *MockWindow) isFocused() bool {
	s := m.Snapshot()
	return s.Focused
}

func (m *MockWindow) focus() { m.do("focus", func(s *MockWindowState) { s.Focused = true }) }

func (m *MockWindow) show() { m.do("show", func(s *MockWindowState) { s.Visible = true }) }

func (m *MockWindow) hide() { m.do("hide", func(s *MockWindowState) { s.Visible = false }) }

func (m *MockWindow) getScreen() (*Screen, error) {
	m.do("getScreen", nil)
	return m.Screen, m.ScreenErr
}

func (m *MockWindow) setFrameless(frameless bool) {
	m.do("setFrameless", func(s *MockWindowState) { s.Frameless = frameless }, frameless)
}

func (m *MockWindow) openContextMenu(menu *Menu, data *ContextMenuData) {
	m.do("openContextMenu", func(*MockWindowState) { m.ContextMenus = append(m.ContextMenus, data) }, describeMenu(menu), data)
}

func (m *MockWindow) nativeWindow() unsafe.Pointer {
	m.do("nativeWindow", nil)
	return nil
}

func (m *MockWindow) startDrag() error {
	m.do("startDrag", nil)
	return m.DragErr
}

func (m *MockWindow) startResize(border string) error {
	m.do("startResize", nil, border)
	return m.ResizeErr
}

func (m *MockWindow) print() error {
	m.do("print", nil)
	return m.PrintErr
}

func (m *MockWindow) setEnabled(enabled bool) {
	m.do("setEnabled", func(s *MockWindowState) { s.Enabled = enabled }, enabled)
}

func (m *MockWindow) physicalBounds() Rect {
	s := m.Snapshot()
	return Rect{X: s.X, Y: s.Y, Width: s.Width, Height: s.Height}
}

func (m *MockWindow) setPhysicalBounds(bounds Rect) {
	m.do("setPhysicalBounds", func(s *MockWindowState) {
		s.X, s.Y, s.Width, s.Height = bounds.X, bounds.Y, bounds.Width, bounds.Height
	}, bounds)
}

func (m *MockWindow) bounds() Rect {
	s := m.Snapshot()
	return Rect{X: s.X, Y: s.Y, Width: s.Width, Height: s.Height}
}

func (m *MockWindow) setBounds(bounds Rect) {
	m.do("setBounds", func(s *MockWindowState) {
		s.X, s.Y, s.Width, s.Height = bounds.X, bounds.Y, bounds.Width, bounds.Height
	}, bounds)
}

func (m *MockWindow) position() (int, int) {
	s := m.Snapshot()
	return s.X, s.Y
}

func (m *MockWindow) setPosition(x int, y int) {
	m.do("setPosition", func(s *MockWindowState) { s.X, s.Y = x, y }, x, y)
}

func (m *MockWindow) centerOnScreen(screen *Screen) {
	id := ""
	if screen != nil {
		id = screen.ID
	}
	m.do("centerOnScreen", nil, id)
}

func (m *MockWindow) relativePosition() (int, int) {
	s := m.Snapshot()
	return s.X, s.Y
}

func (m *MockWindow) setRelativePosition(x int, y int) {
	m.do("setRelativePosition", func(s *MockWindowState) { s.X, s.Y = x, y }, x, y)
}

func (m *MockWindow) flash(enabled bool) { m.do("flash", nil, enabled) }

func (m *MockWindow) handleKeyEvent(acceleratorString string) {
	m.do("handleKeyEvent", nil, acceleratorString)
}

func (m *MockWindow) getBorderSizes() *LRTB {
	m.do("getBorderSizes", nil)
	return m.BorderSizes
}

func (m *MockWindow) setMinimiseButtonState(state ButtonState) {
	m.do("setMinimiseButtonState", nil, state)
}

func (m *MockWindow) setMaximiseButtonState(state ButtonState) {
	m.do("setMaximiseButtonState", nil, state)
}

func (m *MockWindow) setCloseButtonState(state ButtonState) { m.do("setCloseButtonState", nil, state) }

func (m *MockWindow) setFullscreenButtonState(state ButtonState) {
	m.do("setFullscreenButtonState", nil, state)
}

func (m *MockWindow) isIgnoreMouseEvents() bool {
	s := m.Snapshot()
	return s.IgnoreMouseEvents
}

func (m *MockWindow) setIgnoreMouseEvents(ignore bool) {
	m.do("setIgnoreMouseEvents", func(s *MockWindowState) { s.IgnoreMouseEvents = ignore }, ignore)
}

func (m *MockWindow) cut() { m.do("cut", nil) }

func (m *MockWindow) copy() { m.do("copy", nil) }

func (m *MockWindow) paste() { m.do("paste", nil) }

func (m *MockWindow) undo() { m.do("undo", nil) }

func (m *MockWindow) delete() { m.do("delete", nil) }

func (m *MockWindow) selectAll() { m.do("selectAll", nil) }

func (m *MockWindow) redo() { m.do("redo", nil) }

func (m *MockWindow) showMenuBar() { m.do("showMenuBar", nil) }

func (m *MockWindow) hideMenuBar() { m.do("hideMenuBar", nil) }

func (m *MockWindow) toggleMenuBar() { m.do("toggleMenuBar", nil) }

func (m *MockWindow) setMenu(menu *Menu) { m.do("setMenu", nil, describeMenu(menu)) }

func (m *MockWindow) snapAssist() { m.do("snapAssist", nil) }

func (m *MockWindow) setContentProtection(enabled bool) {
	m.do("setContentProtection", func(s *MockWindowState) { s.ContentProtected = enabled }, enabled)
}

func (m *MockWindow) attachModal(modal *WebviewWindow) {
	name := ""
	if modal != nil {
		name = modal.Name()
	}
	m.do("attachModal", nil, name)
}

func (m *MockWindow) setNonClientHitTestRegions(regions []nonClientHitTestRegion) {
	m.do("setNonClientHitTestRegions", func(*MockWindowState) { m.NonClientAreas = regions }, regions)
}

// mockPlatformApp implements platformApp. Work dispatched to the main thread
// runs immediately on the calling goroutine, so nothing needs an event loop.
type mockPlatformApp struct {
	rec *recorder

	mu       sync.Mutex
	quit     chan struct{}
	quitOnce sync.Once

	Screens       []*Screen
	ScreensErr    error
	DarkMode      bool
	AccentColor   string
	CurrentWindow uint
	RunErr        error

	// DialogButton is the label of the button a message dialog "clicks" when
	// shown; empty leaves the dialog unanswered.
	DialogButton string
	// DialogSelections are the paths a file dialog returns, and DialogErr the
	// error it fails with.
	DialogSelections []string
	DialogErr        error
}

var _ platformApp = (*mockPlatformApp)(nil)

func newMockPlatformApp(rec *recorder) *mockPlatformApp {
	return &mockPlatformApp{
		rec:         rec,
		quit:        make(chan struct{}),
		Screens:     []*Screen{mockScreen()},
		AccentColor: "rgb(0,122,255)",
	}
}

func (a *mockPlatformApp) record(method string, args ...any) { a.rec.record("app", method, args...) }

func (a *mockPlatformApp) run() error {
	a.record("run")
	if a.RunErr != nil {
		return a.RunErr
	}
	<-a.quit
	return nil
}

func (a *mockPlatformApp) destroy() {
	a.record("destroy")
	a.quitOnce.Do(func() { close(a.quit) })
}

func (a *mockPlatformApp) setApplicationMenu(menu *Menu) {
	a.record("setApplicationMenu", describeMenu(menu))
}

func (a *mockPlatformApp) name() string {
	a.record("name")
	return "mock"
}

func (a *mockPlatformApp) getCurrentWindowID() uint {
	a.record("getCurrentWindowID")
	return a.CurrentWindow
}

func (a *mockPlatformApp) showAboutDialog(name, description string, icon []byte) {
	a.record("showAboutDialog", name, description, len(icon))
}

func (a *mockPlatformApp) setIcon(icon []byte) { a.record("setIcon", len(icon)) }
func (a *mockPlatformApp) on(id uint)          { a.record("on", id) }
func (a *mockPlatformApp) hide()               { a.record("hide") }
func (a *mockPlatformApp) show()               { a.record("show") }

func (a *mockPlatformApp) dispatchOnMainThread(id uint) {
	mainThreadFunctionStoreLock.Lock()
	fn := mainThreadFunctionStore[id]
	delete(mainThreadFunctionStore, id)
	mainThreadFunctionStoreLock.Unlock()
	if fn == nil {
		panic(fmt.Sprintf("mock platform: unknown main thread function %d", id))
	}
	fn()
}

func (a *mockPlatformApp) isOnMainThread() bool { return false }

func (a *mockPlatformApp) getPrimaryScreen() (*Screen, error) {
	a.record("getPrimaryScreen")
	if a.ScreensErr != nil || len(a.Screens) == 0 {
		return nil, a.ScreensErr
	}
	return a.Screens[0], nil
}

func (a *mockPlatformApp) getScreens() ([]*Screen, error) {
	a.record("getScreens")
	return a.Screens, a.ScreensErr
}

func (a *mockPlatformApp) GetFlags(Options) map[string]any { return map[string]any{} }
func (a *mockPlatformApp) isDarkMode() bool                { return a.DarkMode }
func (a *mockPlatformApp) getAccentColor() string          { return a.AccentColor }

// menuNode is the serialisable description of one menu item.
type menuNode struct {
	Label       string     `json:"label,omitempty"`
	Type        string     `json:"type"`
	Tooltip     string     `json:"tooltip,omitempty"`
	Role        int        `json:"role,omitempty"`
	Accelerator string     `json:"accelerator,omitempty"`
	Disabled    bool       `json:"disabled,omitempty"`
	Checked     bool       `json:"checked,omitempty"`
	Hidden      bool       `json:"hidden,omitempty"`
	Submenu     []menuNode `json:"submenu,omitempty"`
}

// describeMenu renders a menu tree without IDs, pointers or callbacks, so that
// it is stable enough to snapshot.
func describeMenu(menu *Menu) []menuNode {
	if menu == nil {
		return nil
	}
	types := map[menuItemType]string{
		text: "text", separator: "separator", checkbox: "checkbox",
		radio: "radio", submenu: "submenu", sectionHeader: "section-header",
	}
	nodes := []menuNode{}
	for _, item := range menu.items {
		node := menuNode{
			Label:    item.Label(),
			Type:     types[item.itemType],
			Tooltip:  item.Tooltip(),
			Role:     int(item.role),
			Disabled: !item.Enabled(),
			Checked:  item.Checked(),
			Hidden:   item.Hidden(),
		}
		if item.accelerator != nil {
			node.Accelerator = item.accelerator.String()
		}
		if item.submenu != nil {
			node.Submenu = describeMenu(item.submenu)
		}
		nodes = append(nodes, node)
	}
	return nodes
}

type mockMenu struct {
	rec  *recorder
	menu *Menu
}

func (m *mockMenu) update() { m.rec.record("menu", "update", describeMenu(m.menu)) }

type mockSystemTray struct {
	rec *recorder
	id  uint

	BoundsRect  *Rect
	ScreenValue *Screen
	Err         error
}

var _ systemTrayImpl = (*mockSystemTray)(nil)

func (s *mockSystemTray) record(method string, args ...any) {
	s.rec.record(fmt.Sprintf("tray:%d", s.id), method, args...)
}

func (s *mockSystemTray) setLabel(label string)     { s.record("setLabel", label) }
func (s *mockSystemTray) setTooltip(tooltip string) { s.record("setTooltip", tooltip) }
func (s *mockSystemTray) run()                      { s.record("run") }
func (s *mockSystemTray) setIcon(icon []byte)       { s.record("setIcon", len(icon)) }
func (s *mockSystemTray) setMenu(menu *Menu)        { s.record("setMenu", describeMenu(menu)) }
func (s *mockSystemTray) setIconPosition(p IconPosition) {
	s.record("setIconPosition", p)
}
func (s *mockSystemTray) setTemplateIcon(icon []byte) { s.record("setTemplateIcon", len(icon)) }
func (s *mockSystemTray) destroy()                    { s.record("destroy") }
func (s *mockSystemTray) setDarkModeIcon(icon []byte) { s.record("setDarkModeIcon", len(icon)) }
func (s *mockSystemTray) openMenu()                   { s.record("openMenu") }
func (s *mockSystemTray) Show()                       { s.record("Show") }
func (s *mockSystemTray) Hide()                       { s.record("Hide") }

func (s *mockSystemTray) bounds() (*Rect, error) {
	s.record("bounds")
	return s.BoundsRect, s.Err
}

func (s *mockSystemTray) getScreen() (*Screen, error) {
	s.record("getScreen")
	return s.ScreenValue, s.Err
}

func (s *mockSystemTray) positionWindow(window Window, offset int) error {
	s.record("positionWindow", window.Name(), offset)
	return s.Err
}

type mockMenuItem struct {
	rec  *recorder
	name string
}

var _ menuItemImpl = (*mockMenuItem)(nil)

func (m *mockMenuItem) record(method string, args ...any) {
	m.rec.record("menuitem:"+m.name, method, args...)
}

func (m *mockMenuItem) setTooltip(s string)       { m.record("setTooltip", s) }
func (m *mockMenuItem) setLabel(s string)         { m.record("setLabel", s) }
func (m *mockMenuItem) setDisabled(disabled bool) { m.record("setDisabled", disabled) }
func (m *mockMenuItem) setChecked(checked bool)   { m.record("setChecked", checked) }
func (m *mockMenuItem) setHidden(hidden bool)     { m.record("setHidden", hidden) }
func (m *mockMenuItem) setBitmap(bitmap []byte)   { m.record("setBitmap", len(bitmap)) }
func (m *mockMenuItem) destroy()                  { m.record("destroy") }
func (m *mockMenuItem) setAccelerator(a *accelerator) {
	value := ""
	if a != nil {
		value = a.String()
	}
	m.record("setAccelerator", value)
}

type mockClipboard struct {
	rec   *recorder
	value string
	// Fail makes reads and writes report failure.
	Fail bool
}

func (c *mockClipboard) setText(value string) bool {
	c.rec.record("clipboard", "setText", value)
	if c.Fail {
		return false
	}
	c.value = value
	return true
}

func (c *mockClipboard) text() (string, bool) {
	c.rec.record("clipboard", "text")
	return c.value, !c.Fail
}

type mockMessageDialog struct {
	plat   *mockPlatformApp
	dialog *MessageDialog
}

func (d *mockMessageDialog) show() {
	buttons := []string{}
	for _, button := range d.dialog.Buttons {
		buttons = append(buttons, button.Label)
	}
	d.plat.rec.record("dialog:message", "show", d.dialog.DialogType, d.dialog.Title, d.dialog.Message, buttons)
	for _, button := range d.dialog.Buttons {
		if button.Label == d.plat.DialogButton && button.Callback != nil {
			button.Callback()
		}
	}
}

func mockSelections(paths []string) chan string {
	selections := make(chan string, len(paths))
	for _, path := range paths {
		selections <- path
	}
	close(selections)
	return selections
}

type mockOpenFileDialog struct {
	plat   *mockPlatformApp
	dialog *OpenFileDialogStruct
}

func (d *mockOpenFileDialog) show() (chan string, error) {
	d.plat.rec.record("dialog:open", "show", d.dialog.title, d.dialog.allowsMultipleSelection, d.dialog.filters)
	return mockSelections(d.plat.DialogSelections), d.plat.DialogErr
}

type mockSaveFileDialog struct {
	plat   *mockPlatformApp
	dialog *SaveFileDialogStruct
}

func (d *mockSaveFileDialog) show() (chan string, error) {
	d.plat.rec.record("dialog:save", "show", d.dialog.title, d.dialog.filename, d.dialog.filters)
	return mockSelections(d.plat.DialogSelections), d.plat.DialogErr
}

type mockGlobalShortcut struct {
	rec *recorder
	// Err is returned by every operation.
	Err error
}

var _ globalShortcutImpl = (*mockGlobalShortcut)(nil)

func (g *mockGlobalShortcut) register(id int, accel *accelerator) error {
	g.rec.record("shortcut", "register", id, accel.String())
	return g.Err
}

func (g *mockGlobalShortcut) unregister(id int) error {
	g.rec.record("shortcut", "unregister", id)
	return g.Err
}

func (g *mockGlobalShortcut) unregisterAll() error {
	g.rec.record("shortcut", "unregisterAll")
	return g.Err
}

type mockAutostart struct {
	rec             *recorder
	Status          AutostartStatus
	Err             error
	LaunchedAtLogin bool
}

var _ autostartImpl = (*mockAutostart)(nil)

func (a *mockAutostart) enable(opts AutostartOptions) error {
	a.rec.record("autostart", "enable", opts)
	return a.Err
}

func (a *mockAutostart) disable() error {
	a.rec.record("autostart", "disable")
	return a.Err
}

func (a *mockAutostart) status() (AutostartStatus, error) {
	a.rec.record("autostart", "status")
	return a.Status, a.Err
}

func (a *mockAutostart) launchedAtLogin() bool {
	a.rec.record("autostart", "launchedAtLogin")
	return a.LaunchedAtLogin
}
