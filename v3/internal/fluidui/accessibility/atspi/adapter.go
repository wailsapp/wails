// Package atspi exposes detached FluidUI semantics on the Linux accessibility bus.
// It implements the public AT-SPI D-Bus protocol; it does not use GTK or a webview.
package atspi

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	accessibleInterface                   = "org.a11y.atspi.Accessible"
	componentInterface                    = "org.a11y.atspi.Component"
	textInterface                         = "org.a11y.atspi.Text"
	editableTextInterface                 = "org.a11y.atspi.EditableText"
	actionInterface                       = "org.a11y.atspi.Action"
	applicationInterface                  = "org.a11y.atspi.Application"
	valueInterface                        = "org.a11y.atspi.Value"
	cacheInterface                        = "org.a11y.atspi.Cache"
	propertiesInterface                   = "org.freedesktop.DBus.Properties"
	rootPath              dbus.ObjectPath = "/org/a11y/atspi/accessible/root"
	windowPath            dbus.ObjectPath = "/org/a11y/atspi/accessible/window"
	cachePath             dbus.ObjectPath = "/org/a11y/atspi/cache"
)

var (
	ErrClosed      = errors.New("AT-SPI adapter is closed")
	ErrUnsupported = errors.New("AT-SPI adapter requires Linux")
)

// Geometry describes the content area of one window. X/Y are screen pixels;
// Width/Height are logical UI units. Scale converts logical units to pixels.
// Leave ScreenCoordinates false when the compositor does not expose a reliable
// global origin (for example, Wayland). Screen queries then return NotSupported.
type Geometry struct {
	X, Y, Width, Height, Scale float64
	ScreenCoordinates          bool
}

// Options describes the application and window published by an Adapter.
// An empty Locale uses LC_ALL, LC_MESSAGES, LANG, then "C".
type Options struct {
	Name, Locale string
	Geometry     Geometry
	// Active is the native window's activation state, not the retained input focus.
	Active bool
}

type reference struct {
	Bus  string
	Path dbus.ObjectPath
}

var nullReference = reference{"", "/org/a11y/atspi/null"}

type entry struct {
	node     fluidui.AccessibilityNode
	parent   dbus.ObjectPath
	children []dbus.ObjectPath
	index    int32
	role     uint32
	roleName string
	presence uint64
	active   bool
}

type request struct {
	command  *fluidui.AccessibilityRequest
	id       fluidui.AccessibilityID
	action   fluidui.AccessibilityAction
	presence uint64
}

// Adapter owns an accessibility bus connection and one application/window tree.
// Publish copies snapshots. D-Bus callbacks never call the UI provider.
// DrainActions must run on the UI goroutine before the next publication.
type Adapter struct {
	wake          atomic.Pointer[func()]
	publication   sync.Mutex
	mu            sync.RWMutex
	conn          *dbus.Conn
	bus           string
	options       Options
	applicationID int32
	desktop       reference
	entries       map[dbus.ObjectPath]entry
	order         []dbus.ObjectPath
	nextPresence  uint64
	pending       chan request
	closed        bool
	announced     fluidui.AccessibilityAnnouncementCursor
}

// New connects to org.a11y.Bus, exports the application, and registers it with
// the AT-SPI registry. Missing buses and registration failures are returned.
func New(options Options) (*Adapter, error) {
	if runtime.GOOS != "linux" {
		return nil, ErrUnsupported
	}
	geometry, err := normalizedGeometry(options.Geometry)
	if err != nil {
		return nil, err
	}
	options.Geometry = geometry
	if options.Name == "" {
		options.Name = "FluidUI"
	}
	if options.Locale == "" {
		for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
			if options.Locale = os.Getenv(key); options.Locale != "" {
				break
			}
		}
		if options.Locale == "" {
			options.Locale = "C"
		}
	}
	session, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("connect session bus: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var address string
	err = session.Object("org.a11y.Bus", "/org/a11y/bus").CallWithContext(ctx, "org.a11y.Bus.GetAddress", 0).Store(&address)
	session.Close()
	if err != nil {
		return nil, fmt.Errorf("locate accessibility bus: %w", err)
	}
	conn, err := dbus.Connect(address)
	if err != nil {
		return nil, fmt.Errorf("connect accessibility bus: %w", err)
	}
	a := &Adapter{conn: conn, bus: conn.Names()[0], options: options,
		desktop: nullReference, pending: make(chan request, 128)}
	a.entries, a.order, _ = buildSnapshot(nil, options)
	if err = a.exportNodes(); err != nil {
		conn.Close()
		return nil, err
	}
	if err = a.exportCache(); err != nil {
		conn.Close()
		return nil, err
	}
	var desktop reference
	err = conn.Object("org.a11y.atspi.Registry", rootPath).CallWithContext(ctx, "org.a11y.atspi.Socket.Embed", 0, a.ref(rootPath)).Store(&desktop)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("register accessibility application: %w", err)
	}
	a.mu.Lock()
	a.desktop = desktop
	a.mu.Unlock()
	return a, nil
}

// BusName identifies the application for external probes. RootPath is the
// protocol-defined /org/a11y/atspi/accessible/root object.
func (a *Adapter) BusName() string { return a.bus }

// Publish atomically replaces the readable tree with a detached snapshot in
// parent-before-child order. Object paths remain stable for surviving IDs.
// Temporarily hidden nodes may reappear with the same semantic ID and path.
// Calls to absent objects fail; requests queued before an absence cannot act on
// the node after it reappears. Replaced widgets must have a fresh semantic ID.
func (a *Adapter) Publish(nodes []fluidui.AccessibilityNode) error {
	a.publication.Lock()
	defer a.publication.Unlock()
	a.mu.RLock()
	closed, options := a.closed, a.options
	a.mu.RUnlock()
	if closed {
		return ErrClosed
	}
	next, order, err := buildSnapshot(nodes, options)
	if err != nil {
		return err
	}
	old := a.entries // Only publication/Close writes this map; entries are immutable.
	for _, path := range order {
		current := next[path]
		previous, exists := old[path]
		if exists {
			current.presence = previous.presence
		} else {
			a.nextPresence++
			current.presence = a.nextPresence
		}
		next[path] = current
	}
	a.mu.Lock()
	a.entries, a.order = next, order
	a.mu.Unlock()
	return a.emitChanges(old, next, order)
}

// SetGeometry updates window positioning without accessing the UI. Hosts should
// call it after moves, resizes, or display-scale changes. Zero Scale means 1.
func (a *Adapter) SetGeometry(geometry Geometry) error {
	geometry, err := normalizedGeometry(geometry)
	if err != nil {
		return err
	}
	a.publication.Lock()
	defer a.publication.Unlock()
	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return ErrClosed
	}
	if a.options.Geometry == geometry {
		a.mu.Unlock()
		return nil
	}
	a.options.Geometry = geometry
	window := a.entries[windowPath]
	window.node.Bounds = fluidui.Rect{W: geometry.Width, H: geometry.Height}
	window.node.VisibleBounds = window.node.Bounds
	a.entries[windowPath] = window
	order := append([]dbus.ObjectPath(nil), a.order...)
	a.mu.Unlock()
	for _, path := range order {
		if path == rootPath {
			continue
		}
		bounds, dbusErr := (&component{a, path}).GetExtents(0)
		if dbusErr != nil {
			continue
		}
		err = errors.Join(err, a.event(path, "BoundsChanged", "", 0, bounds))
	}
	return err
}

// SetActive publishes native window activation without rebuilding the semantic
// tree. Hosts must call it on activation changes, even when the UI is unchanged.
// Screen readers use this state to choose which application's focus to follow.
func (a *Adapter) SetActive(active bool) error {
	a.publication.Lock()
	defer a.publication.Unlock()
	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return ErrClosed
	}
	if a.options.Active == active {
		a.mu.Unlock()
		return nil
	}
	a.options.Active = active
	window := a.entries[windowPath]
	window.active = active
	a.entries[windowPath] = window
	var focused dbus.ObjectPath
	if active {
		for _, path := range a.order {
			if node := a.entries[path].node; node.Focused && !node.Disabled {
				focused = path
				break
			}
		}
	}
	a.mu.Unlock()
	member, enabled := "Deactivate", int32(0)
	if active {
		member, enabled = "Activate", 1
	}
	err := a.event(windowPath, "StateChanged", "active", enabled, int32(0))
	err = errors.Join(err, a.conn.Emit(windowPath, "org.a11y.atspi.Event.Window."+member, "", int32(0), int32(0), dbus.MakeVariant(int32(0)), map[string]dbus.Variant{}))
	if focused != "" {
		err = errors.Join(err, a.event(focused, "StateChanged", "focused", 1, int32(0)))
	}
	return err
}

// DrainActions processes only requests pending at entry. It revalidates against
// the latest published tree and the provider; hidden, removed or disabled
// widgets cannot receive an action queued before their removal/disablement.
func (a *Adapter) DrainActions(provider fluidui.AccessibilityProvider) int {
	accepted := 0
	for remaining := len(a.pending); remaining > 0; remaining-- {
		r := <-a.pending
		a.mu.RLock()
		e, exists := a.entries[nodePath(r.id)]
		valid := !a.closed && exists && e.presence == r.presence && !e.node.Disabled && e.node.Actions&r.action != 0
		a.mu.RUnlock()
		command := fluidui.AccessibilityRequest{ID: r.id, Action: r.action}
		if r.command != nil {
			command = *r.command
		}
		if valid && fluidui.DispatchAccessibilityRequest(provider, command) {
			accepted++
		}
	}
	return accepted
}

// Close rejects further calls and disconnects from the accessibility bus. The
// registry observes the disconnection and removes the application. Idempotent.
func (a *Adapter) Close() error {
	a.publication.Lock()
	defer a.publication.Unlock()
	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return nil
	}
	a.closed = true
	a.entries = nil
	a.order = nil
	a.mu.Unlock()
	return a.conn.Close()
}

func (a *Adapter) enqueue(path dbus.ObjectPath, action fluidui.AccessibilityAction) (accepted bool, failure *dbus.Error) {
	defer func() {
		if accepted {
			a.wakePending()
		}
	}()
	a.mu.RLock()
	defer a.mu.RUnlock()
	e, err := a.lookup(path)
	if err != nil {
		return false, err
	}
	if e.node.Disabled || e.node.Actions&action == 0 {
		return false, nil
	}
	select {
	case a.pending <- request{id: e.node.ID, action: action, presence: e.presence}:
		return true, nil
	default:
		return false, nil
	}
}

func (a *Adapter) lookup(path dbus.ObjectPath) (entry, *dbus.Error) {
	if e, ok := a.entries[path]; ok && !a.closed {
		return e, nil
	}
	return entry{}, dbusError("org.freedesktop.DBus.Error.UnknownObject", "accessible object no longer exists")
}

func (a *Adapter) ref(path dbus.ObjectPath) reference { return reference{a.bus, path} }
func nodePath(id fluidui.AccessibilityID) dbus.ObjectPath {
	return dbus.ObjectPath("/org/a11y/atspi/accessible/n" + strconv.FormatUint(uint64(id), 10))
}
func dbusError(name, message string) *dbus.Error { return dbus.NewError(name, []any{message}) }
func unsupported() *dbus.Error {
	return dbusError("org.freedesktop.DBus.Error.NotSupported", "operation is not supported by the UI semantics")
}
func invalidArgument() *dbus.Error {
	return dbusError("org.freedesktop.DBus.Error.InvalidArgs", "invalid accessibility argument")
}

func normalizedGeometry(g Geometry) (Geometry, error) {
	if g.Scale == 0 {
		g.Scale = 1
	}
	if !finite(g.X, g.Y, g.Width, g.Height, g.Scale) || g.Width < 0 || g.Height < 0 || g.Scale <= 0 {
		return g, errors.New("invalid accessibility window geometry")
	}
	return g, nil
}

func finite(values ...float64) bool {
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return true
}

func buildSnapshot(nodes []fluidui.AccessibilityNode, options Options) (map[dbus.ObjectPath]entry, []dbus.ObjectPath, error) {
	entries := make(map[dbus.ObjectPath]entry, len(nodes)+2)
	entries[rootPath] = entry{
		node: fluidui.AccessibilityNode{Name: options.Name}, children: []dbus.ObjectPath{windowPath},
		index: -1, role: 75, roleName: "application",
	}
	bounds := fluidui.Rect{W: options.Geometry.Width, H: options.Geometry.Height}
	entries[windowPath] = entry{
		node:   fluidui.AccessibilityNode{Name: options.Name, Bounds: bounds, VisibleBounds: bounds},
		parent: rootPath, role: 23, roleName: "frame", active: options.Active,
	}
	order := make([]dbus.ObjectPath, 0, len(nodes)+2)
	order = append(order, rootPath, windowPath)
	for _, n := range nodes {
		if err := n.Scroll.Validate(); err != nil {
			return nil, nil, err
		}
		if err := n.Text.Validate(); err != nil {
			return nil, nil, err
		}
		path := nodePath(n.ID)
		parent := windowPath
		if n.Parent != 0 {
			parent = nodePath(n.Parent)
		}
		p, parentExists := entries[parent]
		_, duplicate := entries[path]
		role, name := nativeRole(n.Role)
		if n.Text != nil && n.Text.Protected {
			role, name = 40, "password text"
		}
		if n.ID == 0 || duplicate || !parentExists || role == 0 {
			return nil, nil, fmt.Errorf("invalid accessibility ID, parent, or role for %q", n.WidgetID)
		}
		for _, bounds := range []fluidui.Rect{n.Bounds, n.VisibleBounds} {
			if !finite(bounds.X, bounds.Y, bounds.W, bounds.H) || bounds.W < 0 || bounds.H < 0 {
				return nil, nil, fmt.Errorf("invalid accessibility bounds for %q", n.WidgetID)
			}
		}
		if n.Range != nil {
			r := *n.Range
			if !finite(r.Min, r.Max, r.Value) || r.Max < r.Min || r.Value < r.Min || r.Value > r.Max {
				return nil, nil, fmt.Errorf("invalid accessibility range for %q", n.WidgetID)
			}
		}
		entries[path] = entry{node: n.Clone(), parent: parent, index: int32(len(p.children)), role: role, roleName: name}
		p.children = append(p.children, path)
		entries[parent] = p
		order = append(order, path)
	}
	return entries, order, nil
}

// Numeric values are the public AtspiRole/AtspiStateType wire enums from
// GNOME at-spi2-core/atspi/atspi-constants.h, not renderer-specific constants.
func nativeRole(role fluidui.AccessibilityRole) (uint32, string) {
	switch role {
	case fluidui.AccessibilityTextField:
		return 79, "entry"
	case fluidui.AccessibilityTextArea:
		return 61, "text"
	case fluidui.AccessibilityTab:
		return 37, "page tab"
	case fluidui.AccessibilityRadioGroup:
		return 99, "grouping"
	case fluidui.AccessibilityTabList:
		return 38, "page tab list"
	case fluidui.AccessibilityTabPanel:
		return 39, "panel"
	case fluidui.AccessibilityDialog:
		return 16, "dialog"
	case fluidui.AccessibilityAlert:
		return 2, "alert"
	case fluidui.AccessibilityMenu:
		return 33, "menu"
	case fluidui.AccessibilityMenuItem:
		return 35, "menu item"
	case fluidui.AccessibilityMenuItemCheckbox:
		return 8, "check menu item"
	case fluidui.AccessibilityMenuItemRadio:
		return 45, "radio menu item"
	case fluidui.AccessibilityComboBox:
		return 11, "combo box"
	case fluidui.AccessibilityList:
		return 31, "list"
	case fluidui.AccessibilityListItem:
		return 32, "list item"
	case fluidui.AccessibilityTree:
		return 65, "tree"
	case fluidui.AccessibilityTreeItem:
		return 91, "tree item"
	case fluidui.AccessibilityTable:
		return 55, "table"
	case fluidui.AccessibilityRow:
		return 90, "table row"
	case fluidui.AccessibilityCell:
		return 56, "table cell"
	case fluidui.AccessibilityColumnHeader:
		return 57, "table column header"
	case fluidui.AccessibilityGrid:
		return 55, "table"
	case fluidui.AccessibilityLink:
		return 88, "link"
	case fluidui.AccessibilityImage:
		return 27, "image"
	case fluidui.AccessibilitySeparator:
		return 50, "separator"
	case fluidui.AccessibilityButton:
		return 43, "push button"
	case fluidui.AccessibilityCheckbox, fluidui.AccessibilitySwitch:
		return 7, "check box"
	case fluidui.AccessibilityRadio:
		return 44, "radio button"
	case fluidui.AccessibilitySlider:
		return 51, "slider"
	case fluidui.AccessibilitySpinButton:
		return 52, "spin button"
	case fluidui.AccessibilityProgress:
		return 42, "progress bar"
	case fluidui.AccessibilityText:
		return 29, "label"
	case fluidui.AccessibilityGroup:
		return 39, "panel"
	case fluidui.AccessibilityHeading:
		return 83, "heading"
	case fluidui.AccessibilityMenuBar:
		return 34, "menu bar"
	case fluidui.AccessibilityMenuBarItem:
		// GTK publishes a menu bar's titles, each of which opens a menu, as
		// menus, and Orca reads them as "File menu".
		return 33, "menu"
	case fluidui.AccessibilityListBox:
		// A select's open list, as GTK 4 publishes a drop-down's popup.
		return 98, "list box"
	case fluidui.AccessibilityOption:
		return 32, "list item"
	case fluidui.AccessibilityStatus:
		// A polite live region, as GTK 4 publishes GTK_ACCESSIBLE_ROLE_STATUS.
		return 54, "status bar"
	default:
		return 0, ""
	}
}

var stateNames = map[uint32]string{
	7: "editable", 16: "modal", 17: "multi-line", 22: "selectable", 23: "selected", 26: "single-line", 43: "read-only",
	3: "busy", 4: "checked", 5: "collapsed", 8: "enabled", 9: "expandable", 10: "expanded",
	11: "focusable", 12: "focused", 20: "pressed", 24: "sensitive", 25: "showing", 30: "visible",
	32: "indeterminate", 36: "invalid-entry", 41: "checkable", 42: "has-popup",
}

func entryStates(e entry) []uint32 {
	result := entryStateBits(e)
	return result[:]
}

func entryStateBits(e entry) [2]uint32 {
	result := stateBits(e.node)
	if e.active {
		result[0] |= 1 << 1 // ATSPI_STATE_ACTIVE
	}
	return result
}

func states(n fluidui.AccessibilityNode) []uint32 {
	result := stateBits(n)
	return result[:]
}

func stateBits(n fluidui.AccessibilityNode) [2]uint32 {
	var result [2]uint32
	set := func(index uint32, enabled bool) {
		if enabled {
			result[index/32] |= 1 << (index % 32)
		}
	}
	set(7, n.Text != nil && !n.Text.ReadOnly && !n.Disabled)
	set(16, n.Modal)
	set(17, n.Text != nil && n.Text.Multiline)
	set(22, n.Selected != "")
	set(23, n.Selected == fluidui.AccessibilityTrue)
	set(26, n.Text != nil && !n.Text.Multiline)
	set(43, n.Text != nil && n.Text.ReadOnly)
	set(3, n.Busy)
	set(4, n.Checked == fluidui.AccessibilityTrue)
	set(5, n.Expanded == fluidui.AccessibilityFalse)
	set(8, !n.Disabled)
	set(9, n.Expanded != "")
	set(10, n.Expanded == fluidui.AccessibilityTrue)
	set(11, n.Actions&fluidui.AccessibilityFocus != 0 && !n.Disabled)
	set(12, n.Focused && !n.Disabled)
	set(20, n.Pressed == fluidui.AccessibilityTrue)
	set(24, !n.Disabled)
	set(25, !n.Offscreen)
	set(30, true)
	set(32, n.Checked == fluidui.AccessibilityMixed)
	set(36, n.Invalid)
	set(41, n.Checked != "")
	set(42, n.Popup != "")
	return result
}

// interfaceCapabilities is the exact, comparable shape exposed through D-Bus.
// Publication compares this value without constructing temporary name slices.
type interfaceCapabilities struct {
	application, action, text, editableText, selection, table, cell, value bool
}

func capabilities(path dbus.ObjectPath, e entry) interfaceCapabilities {
	n := e.node
	hasAction := false
	for _, action := range nativeActions {
		if n.Actions&action != 0 {
			hasAction = true
			break
		}
	}
	return interfaceCapabilities{
		application: path == rootPath, action: hasAction,
		text: n.Text != nil, editableText: n.Text != nil && !n.Text.ReadOnly,
		selection: selectionContainer(n.Role), table: tableRole(n.Role),
		cell: n.Role == fluidui.AccessibilityCell, value: n.Range != nil,
	}
}

func interfaces(path dbus.ObjectPath, e entry) []string {
	c := capabilities(path, e)
	result := []string{accessibleInterface, componentInterface}
	if c.application {
		result = append(result, applicationInterface)
	}
	if c.action {
		result = append(result, actionInterface)
	}
	if c.text {
		result = append(result, textInterface)
	}
	if c.editableText {
		result = append(result, editableTextInterface)
	}
	if c.selection {
		result = append(result, selectionInterface)
	}
	if c.table {
		result = append(result, tableInterface)
	}
	if c.cell {
		result = append(result, tableCellInterface)
	}
	if c.value {
		result = append(result, valueInterface)
	}
	return result
}

var nativeActions = [...]fluidui.AccessibilityAction{fluidui.AccessibilityActivate, fluidui.AccessibilityIncrement, fluidui.AccessibilityDecrement, fluidui.AccessibilitySelect, fluidui.AccessibilityExpand, fluidui.AccessibilityCollapse, fluidui.AccessibilityScrollIntoView}

func nodeActions(n fluidui.AccessibilityNode) []fluidui.AccessibilityAction {
	var result []fluidui.AccessibilityAction
	// Activation is the default action. Focus is exposed through Component.
	for _, action := range nativeActions {
		if n.Actions&action != 0 {
			result = append(result, action)
		}
	}
	return result
}

// SetWake installs a thread-safe notification for accepted native requests.
// The callback runs outside adapter locks; it must only schedule a UI update.
// Passing nil clears it. The callback may be replaced while native readers run.
func (a *Adapter) SetWake(wake func()) {
	if wake == nil {
		a.wake.Store(nil)
	} else {
		a.wake.Store(&wake)
	}
}
func (a *Adapter) wakePending() {
	if callback := a.wake.Load(); callback != nil {
		(*callback)()
	}
}
