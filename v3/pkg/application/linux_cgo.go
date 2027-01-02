//go:build linux && cgo && !gtk3 && !android && !server && !purego && !fluidui

package application

import (
	"fmt"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/assetserver/webview"
	"github.com/wailsapp/wails/v3/pkg/events"
)

/*
#cgo linux pkg-config: gtk4 webkitgtk-6.0

#include "linux_cgo.h"
*/
import "C"

// Calloc handles alloc/dealloc of C data
type Calloc struct {
	pool []unsafe.Pointer
}

// NewCalloc creates a new allocator. Returns a pointer so the allocation
// pool is shared across calls without copying.
func NewCalloc() *Calloc {
	return &Calloc{}
}

// String creates a new C string and retains a reference to it.
func (c *Calloc) String(in string) *C.char {
	result := C.CString(in)
	c.pool = append(c.pool, unsafe.Pointer(result))
	return result
}

// Free frees all allocated C memory
func (c *Calloc) Free() {
	for _, str := range c.pool {
		C.free(str)
	}
	c.pool = nil
}

type windowPointer *C.GtkWindow
type identifier C.uint
type pointer unsafe.Pointer
type GSList C.GSList
type GSListPointer *GSList

var (
	nilPointer    pointer       = nil
	nilRadioGroup GSListPointer = nil
)

var (
	// gtkSignalToMenuItem is written by attachMenuHandler from whichever
	// goroutine builds the menu and read by menuActionActivated on the GTK
	// main thread, so it must be lock-protected.
	gtkSignalToMenuItem     map[uint]*MenuItem
	gtkSignalToMenuItemLock sync.RWMutex
	mainThreadId            *C.GThread
)

var (
	registerURIScheme  sync.Once
	fixSignalHandlers  sync.Once
	framelessWindowCSS sync.Once
)

const framelessWindowClass = "wails-frameless"

func init() {
	gtkSignalToMenuItem = map[uint]*MenuItem{}
	mainThreadId = C.g_thread_self()
}

// mainthread stuff
func dispatchOnMainThread(id uint) {
	C.dispatchOnMainThread(C.uint(id))
}

//export dispatchOnMainThreadCallback
func dispatchOnMainThreadCallback(callbackID C.uint) {
	executeOnMainThread(uint(callbackID))
}

//export activateLinux
func activateLinux(data pointer) {
	app := getNativeApplication()
	app.markActivated()
	processApplicationEvent(C.uint(events.Linux.ApplicationStartup), data)
}

//export processApplicationEvent
func processApplicationEvent(eventID C.uint, data pointer) {
	dispatchApplicationEvent(uint(eventID))
}

func isOnMainThread() bool {
	threadId := C.g_thread_self()
	return threadId == mainThreadId
}

// implementation below
func appName() string {
	// The returned string is owned by GLib (it must not be modified or freed)
	// and may be NULL if no application name has been set.
	name := C.g_get_application_name()
	if name == nil {
		return ""
	}
	return C.GoString(name)
}

func appNew(appId string) pointer {
	C.install_signal_handlers()

	nameC := C.CString(appId)
	defer C.free(unsafe.Pointer(nameC))
	return pointer(C.gtk_application_new(nameC, C.APPLICATION_DEFAULT_FLAGS))
}

func setProgramName(prgName string) {
	cPrgName := C.CString(prgName)
	defer C.free(unsafe.Pointer(cPrgName))
	C.g_set_prgname(cPrgName)
}

func appRun(app pointer) error {
	application := (*C.GApplication)(app)
	C.g_application_hold(application)

	signal := C.CString("activate")
	defer C.free(unsafe.Pointer(signal))
	C.signal_connect(unsafe.Pointer(application), signal, C.activateLinux, 0)
	status := C.g_application_run(application, 0, nil)
	// The GTK main loop has stopped. Tell the asset-server webview layer to stop
	// marshalling WebKit calls onto it, so any request still being completed on a
	// worker goroutine runs inline instead of blocking on a loop that is gone.
	// See #5631.
	webview.DisableMainThreadDispatch()
	C.g_application_release(application)
	C.g_object_unref(C.gpointer(app))

	var err error
	if status != 0 {
		err = fmt.Errorf("exit code: %d", status)
	}
	return err
}

func (w *linuxWebviewWindow) contextMenuShow(menu pointer, data *ContextMenuData) {
	// GTK4: present the GMenu model as a GtkPopoverMenu anchored to the
	// webview at the click coordinates (which are relative to the webview).
	C.show_context_menu(
		(*C.GtkWidget)(w.webview),
		(*C.GMenu)(menu),
		C.int(data.X),
		C.int(data.Y),
	)
}

// activeWindow is the native half of getCurrentWindowID.
func activeWindow(application pointer) (windowPointer, bool) {
	window := (*C.GtkWindow)(C.gtk_application_get_active_window((*C.GtkApplication)(application)))
	return windowPointer(window), window != nil
}

func (a *linuxApp) getWindows() []pointer {
	result := []pointer{}
	// gtk_application_get_windows returns NULL when there are no windows.
	windows := C.gtk_application_get_windows((*C.GtkApplication)(a.application))
	for ; windows != nil; windows = windows.next {
		result = append(result, pointer(windows.data))
	}
	return result
}

func clipboardGet() string {
	cText := C.clipboard_get_text_sync()
	if cText != nil {
		result := C.GoString(cText)
		C.clipboard_free_text(cText)
		return result
	}
	return ""
}

func clipboardSet(text string) {
	display := C.gdk_display_get_default()
	clip := C.gdk_display_get_clipboard(display)
	cText := C.CString(text)
	C.gdk_clipboard_set_text(clip, cText)
	C.free(unsafe.Pointer(cText))
}

// Menu - GTK4 uses GMenu/GAction instead of GtkMenu

// menuItemActions is written during menu construction (any goroutine) and read
// from API goroutines (setChecked/setDisabled/accelerators), so it shares a
// lock with its counter.
var menuItemActionCounter uint32 = 0
var menuItemActions = make(map[uint]string)
var menuItemActionsLock sync.RWMutex
var menuItemIds = make(map[pointer]uint)

// menuItemRadioGroups maps a radio item's id to its shared group action
// ("radio_group_N"). Guarded by menuItemIdsMutex.
var menuItemRadioGroups = make(map[uint]string)
var menuItemIdsMutex sync.RWMutex

func generateActionName(itemId uint) string {
	menuItemActionsLock.Lock()
	defer menuItemActionsLock.Unlock()
	menuItemActionCounter++
	name := fmt.Sprintf("action_%d", menuItemActionCounter)
	menuItemActions[itemId] = name
	return name
}

func lookupActionName(itemId uint) (string, bool) {
	menuItemActionsLock.RLock()
	defer menuItemActionsLock.RUnlock()
	name, ok := menuItemActions[itemId]
	return name, ok
}

//export menuActionActivated
func menuActionActivated(id C.guint) {
	menuItemActivatedByID(uint(id))
}

func menuNewSection() pointer {
	return pointer(C.g_menu_new())
}

func menuAppendSection(menu *Menu, section pointer) {
	if menu.impl == nil {
		return
	}
	impl := menu.impl.(*linuxMenu)
	if impl.native == nil {
		return
	}
	gmenu := (*C.GMenu)(impl.native)
	C.g_menu_append_section(gmenu, nil, (*C.GMenuModel)(section))
}

var menuItemCounters = make(map[pointer]int)
var menuItemCountersLock sync.Mutex

func menuAppend(parent *Menu, menu *MenuItem, hidden bool) {
	if parent.impl == nil || menu.impl == nil {
		return
	}
	parentImpl := parent.impl.(*linuxMenu)
	menuImpl := menu.impl.(*linuxMenuItem)
	if parentImpl.native == nil || menuImpl.native == nil {
		return
	}
	gmenu := (*C.GMenu)(parentImpl.native)
	gitem := (*C.GMenuItem)(menuImpl.native)

	menuImpl.parentMenu = parentImpl.native
	menuImpl.isHidden = hidden

	menuItemCountersLock.Lock()
	menuImpl.menuIndex = menuItemCounters[parentImpl.native]
	menuItemCounters[parentImpl.native]++
	menuItemCountersLock.Unlock()

	if !hidden {
		C.g_menu_append_item(gmenu, gitem)
	}
}

// menuClear removes every item from the menu's native GMenu so that it can be
// rebuilt from scratch on Menu.Update() (#5464). The per-menu append counter is
// reset too, so rebuilt items get fresh 0-based positions (menuIndex is used by
// menu_remove_item for hide/show). This mirrors the GTK3/purego menuClear.
func menuClear(menu *Menu) {
	if menu.impl == nil {
		return
	}
	impl := menu.impl.(*linuxMenu)
	if impl.native == nil {
		return
	}
	C.g_menu_remove_all((*C.GMenu)(impl.native))
	menuItemCountersLock.Lock()
	delete(menuItemCounters, impl.native)
	menuItemCountersLock.Unlock()
}

func menuBarNew() pointer {
	gmenu := C.g_menu_new()
	C.set_app_menu_model(gmenu)
	return pointer(gmenu)
}

func menuNew() pointer {
	return pointer(C.g_menu_new())
}

//export handleClick
func handleClick(idPtr unsafe.Pointer) {
}

func menuItemChecked(widget pointer) bool {
	if widget == nil {
		return false
	}
	menuItemIdsMutex.RLock()
	itemId, exists := menuItemIds[widget]
	radioGroup, isRadio := menuItemRadioGroups[itemId]
	menuItemIdsMutex.RUnlock()
	if !exists {
		return false
	}
	if isRadio {
		return getActionStateString(radioGroup) == radioItemTarget(itemId)
	}
	actionName, ok := lookupActionName(itemId)
	if !ok {
		return false
	}
	cName := C.CString(actionName)
	defer C.free(unsafe.Pointer(cName))
	return C.get_action_state(cName) != 0
}

func menuItemNew(label string, bitmap []byte) pointer {
	return nil
}

func menuItemNewWithId(label string, bitmap []byte, itemId uint) pointer {
	cLabel := C.CString(label)
	defer C.free(unsafe.Pointer(cLabel))
	actionName := generateActionName(itemId)
	cAction := C.CString(actionName)
	defer C.free(unsafe.Pointer(cAction))

	gitem := C.create_menu_item(cLabel, cAction, C.guint(itemId))

	menuItemIdsMutex.Lock()
	menuItemIds[pointer(gitem)] = itemId
	menuItemIdsMutex.Unlock()
	return pointer(gitem)
}

func menuItemDestroy(widget pointer) {
	if widget != nil {
		C.g_object_unref(C.gpointer(widget))
	}
}

func menuItemSetHidden(item *linuxMenuItem, hidden bool) {
	if item.parentMenu == nil {
		return
	}
	gmenu := (*C.GMenu)(item.parentMenu)
	gitem := (*C.GMenuItem)(item.native)

	if hidden {
		C.menu_remove_item(gmenu, C.gint(item.menuIndex))
	} else {
		C.menu_insert_item(gmenu, C.gint(item.menuIndex), gitem)
	}
}

func menuItemAddProperties(menuItem *C.GtkWidget, label string, bitmap []byte) pointer {
	return nil
}

func menuCheckItemNew(label string, bitmap []byte) pointer {
	return nil
}

func menuCheckItemNewWithId(label string, bitmap []byte, itemId uint, checked bool) pointer {
	cLabel := C.CString(label)
	defer C.free(unsafe.Pointer(cLabel))
	actionName := generateActionName(itemId)
	cAction := C.CString(actionName)
	defer C.free(unsafe.Pointer(cAction))

	initialState := C.gboolean(0)
	if checked {
		initialState = C.gboolean(1)
	}

	gitem := C.create_check_menu_item(cLabel, cAction, C.guint(itemId), initialState)

	menuItemIdsMutex.Lock()
	menuItemIds[pointer(gitem)] = itemId
	menuItemIdsMutex.Unlock()
	return pointer(gitem)
}

func menuItemSetChecked(widget pointer, checked bool) {
	if widget == nil {
		return
	}
	menuItemIdsMutex.RLock()
	itemId, exists := menuItemIds[widget]
	radioGroup, isRadio := menuItemRadioGroups[itemId]
	menuItemIdsMutex.RUnlock()
	if !exists {
		return
	}
	if isRadio {
		// Only selecting makes sense for a radio item. Clearing a member is a
		// no-op: the group always holds the selected item's target, and the
		// member that becomes selected overwrites it.
		if checked {
			setActionStateString(radioGroup, radioItemTarget(itemId))
		}
		return
	}
	actionName, ok := lookupActionName(itemId)
	if !ok {
		return
	}
	cName := C.CString(actionName)
	defer C.free(unsafe.Pointer(cName))
	state := C.gboolean(0)
	if checked {
		state = C.gboolean(1)
	}
	C.set_action_state(cName, state)
}

func menuItemSetDisabled(widget pointer, disabled bool) {
	if widget == nil {
		return
	}
	menuItemIdsMutex.RLock()
	itemId, exists := menuItemIds[widget]
	menuItemIdsMutex.RUnlock()
	if !exists {
		return
	}
	actionName, ok := lookupActionName(itemId)
	if !ok {
		return
	}
	cName := C.CString(actionName)
	defer C.free(unsafe.Pointer(cName))
	enabled := C.gboolean(1)
	if disabled {
		enabled = C.gboolean(0)
	}
	C.set_action_enabled(cName, enabled)
}

func menuItemSetLabel(widget pointer, label string) {
	if widget == nil {
		return
	}
	cLabel := C.CString(label)
	defer C.free(unsafe.Pointer(cLabel))
	C.g_menu_item_set_label((*C.GMenuItem)(widget), cLabel)
}

// menuItemSetIdAttribute tags a GMenuItem with its Wails id. The attribute is
// copied into the model with the item, so menuModelReplaceItem can find the
// model's copy without relying on its position.
func menuItemSetIdAttribute(widget pointer, itemId uint) {
	cName := C.CString(menuItemIdAttribute)
	defer C.free(unsafe.Pointer(cName))
	C.g_menu_item_set_attribute_value((*C.GMenuItem)(widget), cName, C.g_variant_new_uint32(C.guint32(itemId)))
}

// menuModelReplaceItem swaps the copy of item held by model for item itself,
// so the copy picks up changes made to the original after it was appended.
// Hidden items are not in the model and are left alone.
func menuModelReplaceItem(model, item pointer, itemId uint) {
	gmodel := (*C.GMenuModel)(model)
	cName := C.CString(menuItemIdAttribute)
	defer C.free(unsafe.Pointer(cName))
	n := C.g_menu_model_get_n_items(gmodel)
	for i := C.gint(0); i < n; i++ {
		v := C.g_menu_model_get_item_attribute_value(gmodel, i, cName, nil)
		if v == nil {
			continue
		}
		id := C.g_variant_get_uint32(v)
		C.g_variant_unref(v)
		if uint(id) == itemId {
			C.menu_remove_item((*C.GMenu)(model), i)
			C.menu_insert_item((*C.GMenu)(model), i, (*C.GMenuItem)(item))
			return
		}
	}
}

// setActionStateString and getActionStateString handle the string-typed state
// of a radio group action, whose state is the selected item's target.
func setActionStateString(actionName, value string) {
	cName := C.CString(actionName)
	defer C.free(unsafe.Pointer(cName))
	cValue := C.CString(value)
	defer C.free(unsafe.Pointer(cValue))
	C.set_action_state_string(cName, cValue)
}

func getActionStateString(actionName string) string {
	cName := C.CString(actionName)
	defer C.free(unsafe.Pointer(cName))
	s := C.get_action_state_string(cName)
	if s == nil {
		return ""
	}
	defer C.g_free(C.gpointer(unsafe.Pointer(s)))
	return C.GoString(s)
}

func menuRadioItemNew(group *GSList, label string) pointer {
	return nil
}

func menuRadioItemNewWithId(label string, itemId uint, checked bool) pointer {
	cLabel := C.CString(label)
	defer C.free(unsafe.Pointer(cLabel))
	actionName := generateActionName(itemId)
	cAction := C.CString(actionName)
	defer C.free(unsafe.Pointer(cAction))

	initialState := C.gboolean(0)
	if checked {
		initialState = C.gboolean(1)
	}

	gitem := C.create_check_menu_item(cLabel, cAction, C.guint(itemId), initialState)

	menuItemIdsMutex.Lock()
	menuItemIds[pointer(gitem)] = itemId
	menuItemIdsMutex.Unlock()
	return pointer(gitem)
}

func menuRadioItemNewWithGroup(label string, itemId uint, groupId uint, checkedId uint) pointer {
	cLabel := C.CString(label)
	defer C.free(unsafe.Pointer(cLabel))

	actionName := fmt.Sprintf("radio_group_%d", groupId)
	cAction := C.CString(actionName)
	defer C.free(unsafe.Pointer(cAction))

	targetValue := fmt.Sprintf("%d", itemId)
	cTarget := C.CString(targetValue)
	defer C.free(unsafe.Pointer(cTarget))

	initialValue := fmt.Sprintf("%d", checkedId)
	cInitial := C.CString(initialValue)
	defer C.free(unsafe.Pointer(cInitial))

	gitem := C.create_radio_menu_item(cLabel, cAction, cTarget, cInitial, C.guint(itemId))

	menuItemIdsMutex.Lock()
	menuItemIds[pointer(gitem)] = itemId
	menuItemRadioGroups[itemId] = actionName
	menuItemIdsMutex.Unlock()
	return pointer(gitem)
}

// Keyboard accelerator support for GTK4 menus

// parseKeyGTK converts a Wails key string to a GDK keysym value
func parseKeyGTK(key string) C.guint {
	// Check named keys first
	if result, found := gtk4NamedKeys[key]; found {
		return C.guint(result)
	}
	// For single character keys, convert using gdk_unicode_to_keyval
	if len(key) != 1 {
		return C.guint(0)
	}
	keyval := rune(key[0])
	return C.gdk_unicode_to_keyval(C.guint(keyval))
}

// parseModifiersGTK converts Wails modifiers to GDK modifier type
func parseModifiersGTK(modifiers []modifier) C.GdkModifierType {
	var result C.GdkModifierType

	for _, mod := range modifiers {
		switch mod {
		case ShiftKey:
			result |= C.GDK_SHIFT_MASK
		case ControlKey, CmdOrCtrlKey:
			result |= C.GDK_CONTROL_MASK
		case OptionOrAltKey:
			result |= C.GDK_ALT_MASK
		case SuperKey:
			result |= C.GDK_SUPER_MASK
		}
	}
	return result
}

// acceleratorToGTK converts a Wails accelerator to GTK key/modifiers
func acceleratorToGTK(accel *accelerator) (C.guint, C.GdkModifierType) {
	key := parseKeyGTK(accel.Key)
	mods := parseModifiersGTK(accel.Modifiers)
	return key, mods
}

// setMenuItemAccelerator sets the keyboard accelerator for a menu item
// This uses gtk_application_set_accels_for_action to register the shortcut
func setMenuItemAccelerator(itemId uint, accel *accelerator) {
	if accel == nil {
		return
	}

	// Look up the action name for this menu item
	actionName, ok := lookupActionName(itemId)
	if !ok {
		return
	}

	// Get the GtkApplication pointer
	app := getNativeApplication()
	if app == nil || app.application == nil {
		return
	}

	// Convert accelerator to GTK format
	key, mods := acceleratorToGTK(accel)
	if key == 0 {
		return
	}

	// Build accelerator string using GTK's function
	accelString := C.build_accelerator_string(key, mods)
	if accelString == nil {
		return
	}
	defer C.g_free(C.gpointer(accelString))

	// Set the accelerator on the application
	cActionName := C.CString(actionName)
	defer C.free(unsafe.Pointer(cActionName))
	C.set_action_accelerator((*C.GtkApplication)(app.application), cActionName, accelString)
}

// clearMenuItemAccelerator removes every accelerator GTK holds for the item's
// action.
func clearMenuItemAccelerator(itemId uint) {
	actionName, ok := lookupActionName(itemId)
	if !ok {
		return
	}
	app := getNativeApplication()
	if app == nil || app.application == nil {
		return
	}
	cFullName := C.CString("app." + actionName)
	defer C.free(unsafe.Pointer(cFullName))
	// A NULL-terminated list with no entries clears the action's accelerators.
	var none [1]*C.char
	C.gtk_application_set_accels_for_action((*C.GtkApplication)(app.application), cFullName, &none[0])
}

// screen related
func getScreenByIndex(display *C.GdkDisplay, index int) *Screen {
	monitors := C.gdk_display_get_monitors(display)
	monitor := (*C.GdkMonitor)(C.g_list_model_get_item(monitors, C.guint(index)))
	if monitor == nil {
		return nil
	}
	defer C.g_object_unref(C.gpointer(monitor))

	var geometry C.GdkRectangle
	C.gdk_monitor_get_geometry(monitor, &geometry)
	// Use gdk_monitor_get_scale (GTK 4.14+) for fractional scaling support
	scaleFactor := float64(C.gdk_monitor_get_scale(monitor))
	name := C.gdk_monitor_get_model(monitor)

	// GTK4's gdk_monitor_get_geometry returns logical (DIP) coordinates.
	// PhysicalBounds needs physical pixel dimensions for proper DPI scaling.
	x := int(geometry.x)
	y := int(geometry.y)
	width := int(geometry.width)
	height := int(geometry.height)

	return &Screen{
		ID:          fmt.Sprintf("%d", index),
		Name:        C.GoString(name),
		IsPrimary:   index == primaryMonitorIndex(display),
		ScaleFactor: float32(scaleFactor),
		X:           x,
		Y:           y,
		Size: Size{
			Height: height,
			Width:  width,
		},
		Bounds: Rect{
			X:      x,
			Y:      y,
			Height: height,
			Width:  width,
		},
		PhysicalBounds: Rect{
			X:      int(float64(x) * scaleFactor),
			Y:      int(float64(y) * scaleFactor),
			Height: int(float64(height) * scaleFactor),
			Width:  int(float64(width) * scaleFactor),
		},
		WorkArea: Rect{
			X:      x,
			Y:      y,
			Height: height,
			Width:  width,
		},
		PhysicalWorkArea: Rect{
			X:      int(float64(x) * scaleFactor),
			Y:      int(float64(y) * scaleFactor),
			Height: int(float64(height) * scaleFactor),
			Width:  int(float64(width) * scaleFactor),
		},
		Rotation: 0.0,
	}
}

func getScreens(app pointer) ([]*Screen, error) {
	var screens []*Screen
	display := C.gdk_display_get_default()
	monitors := C.gdk_display_get_monitors(display)
	count := C.g_list_model_get_n_items(monitors)
	for i := 0; i < int(count); i++ {
		screens = append(screens, getScreenByIndex(display, i))
	}
	return screens, nil
}

// getAllScreens returns every monitor without needing an application pointer.
func getAllScreens() ([]*Screen, error) {
	return getScreens(nil)
}

// widgets
func (w *linuxWebviewWindow) setEnabled(enabled bool) {
	C.gtk_widget_set_sensitive(w.gtkWidget(), C.gboolean(btoi(enabled)))
}

func widgetSetVisible(widget pointer, hidden bool) {
	C.gtk_widget_set_visible((*C.GtkWidget)(widget), C.gboolean(btoi(!hidden)))
}

// releaseWebview disposes the webview of a window that closes. GTK3's
// gtk_widget_destroy disposed the child widgets, which closed the WebKit page
// and stopped its web process. GTK4's gtk_window_destroy does not, and
// windowNew keeps a reference to the window, so the WebKitWebView and its web
// process stayed alive. Dispose the webview here to do what GTK3 did. See #6505.
func (w *linuxWebviewWindow) releaseWebview() {
	if w.webview == nil {
		return
	}
	webview := (*C.GtkWidget)(w.webview)
	w.webview = nil
	// Stop active loads before destroying the view so outstanding custom
	// scheme requests release their native references and cancel their handlers.
	C.webkit_web_view_stop_loading(C.webkit_web_view(webview))
	// The window holds a strong reference to its focus widget, which is the
	// webview once the page has had focus. Only disposing the window drops it.
	C.gtk_window_set_focus(w.gtkWindow(), nil)
	C.gtk_window_set_default_widget(w.gtkWindow(), nil)
	C.g_object_ref(C.gpointer(webview))
	if parent := C.gtk_widget_get_parent(webview); parent != nil {
		C.gtk_box_remove((*C.GtkBox)(unsafe.Pointer(parent)), webview)
	}
	C.g_object_run_dispose((*C.GObject)(unsafe.Pointer(webview)))
	C.g_object_unref(C.gpointer(webview))
}

func (w *linuxWebviewWindow) close() {
	w.releaseWebview()
	C.gtk_window_destroy(w.gtkWindow())
	getNativeApplication().unregisterWindow(windowPointer(w.window))
}

func (w *linuxWebviewWindow) enableDND() {
	C.enableDND((*C.GtkWidget)(w.webview), C.uintptr_t(w.parent.id))
}

func (w *linuxWebviewWindow) disableDND() {
	C.disableDND((*C.GtkWidget)(w.webview), C.uintptr_t(w.parent.id))
}

func (w *linuxWebviewWindow) execJS(js string) {
	if w.webview == nil {
		return
	}
	InvokeAsync(func() {
		value := C.CString(js)
		defer C.free(unsafe.Pointer(value))
		// WebKitGTK 6.0 uses webkit_web_view_evaluate_javascript
		C.webkit_web_view_evaluate_javascript(w.webKitWebView(),
			value,
			C.gssize(len(js)),
			nil,
			nil,
			nil,
			nil,
			nil)
	})
}

// Preallocated buffer for drag-over JS calls
var dragOverJSBuffer = C.CString(strings.Repeat(" ", 64))
var emptyWorldName = C.CString("")

func (w *linuxWebviewWindow) execJSDragOver(x, y int) {
	buf := (*[64]byte)(unsafe.Pointer(dragOverJSBuffer))
	n := copy(buf[:], "window._wails.handleDragOver(")
	n += writeInt(buf[n:], x)
	buf[n] = ','
	n++
	n += writeInt(buf[n:], y)
	buf[n] = ')'
	n++
	buf[n] = 0

	C.webkit_web_view_evaluate_javascript(w.webKitWebView(),
		dragOverJSBuffer,
		C.gssize(n),
		nil,
		emptyWorldName,
		nil,
		nil,
		nil)
}

func getMousePosition() (int, int, *Screen) {
	display := C.gdk_display_get_default()
	if display == nil {
		return 0, 0, nil
	}

	monitors := C.gdk_display_get_monitors(display)
	if monitors == nil {
		return 0, 0, nil
	}

	n := C.g_list_model_get_n_items(monitors)
	if n == 0 {
		return 0, 0, nil
	}

	// Prefer the monitor under the pointer. GTK4 has no portable global
	// pointer query: X11 exposes one through XQueryPointer, and Hyprland/Sway
	// expose the cursor through their IPC. Only when neither is available do we
	// fall back to the first monitor, as before. GTK4's getScreens has no error
	// path today; an empty list leaves screenAtPoint returning nil below.
	screens, _ := getScreens(nil)
	var pointerX, pointerY C.int
	if C.pointer_position_x11(display, &pointerX, &pointerY) != 0 {
		if screen := screenAtPoint(screens, int(pointerX), int(pointerY)); screen != nil {
			return int(pointerX), int(pointerY), screen
		}
	}
	if cursorX, cursorY, ok := getCursorPositionFromCompositor(); ok {
		if screen := screenAtPoint(screens, cursorX, cursorY); screen != nil {
			return cursorX, cursorY, screen
		}
	}

	var primaryMonitor *C.GdkMonitor
	for i := C.guint(0); i < n; i++ {
		mon := (*C.GdkMonitor)(C.g_list_model_get_item(monitors, i))
		if mon != nil {
			primaryMonitor = mon
			break
		}
	}

	if primaryMonitor == nil {
		return 0, 0, nil
	}

	var geometry C.GdkRectangle
	C.gdk_monitor_get_geometry(primaryMonitor, &geometry)
	// Use gdk_monitor_get_scale (GTK 4.14+) for fractional scaling support
	scaleFactor := float64(C.gdk_monitor_get_scale(primaryMonitor))
	name := C.gdk_monitor_get_model(primaryMonitor)

	// GTK4's gdk_monitor_get_geometry returns logical (DIP) coordinates.
	// PhysicalBounds needs physical pixel dimensions for proper DPI scaling.
	x := int(geometry.x)
	y := int(geometry.y)
	width := int(geometry.width)
	height := int(geometry.height)

	screen := &Screen{
		ID:          "0",
		Name:        C.GoString(name),
		ScaleFactor: float32(scaleFactor),
		X:           x,
		Y:           y,
		Size: Size{
			Height: height,
			Width:  width,
		},
		Bounds: Rect{
			X:      x,
			Y:      y,
			Height: height,
			Width:  width,
		},
		WorkArea: Rect{
			X:      x,
			Y:      y,
			Height: height,
			Width:  width,
		},
		PhysicalBounds: Rect{
			X:      int(float64(x) * scaleFactor),
			Y:      int(float64(y) * scaleFactor),
			Height: int(float64(height) * scaleFactor),
			Width:  int(float64(width) * scaleFactor),
		},
		PhysicalWorkArea: Rect{
			X:      int(float64(x) * scaleFactor),
			Y:      int(float64(y) * scaleFactor),
			Height: int(float64(height) * scaleFactor),
			Width:  int(float64(width) * scaleFactor),
		},
		IsPrimary: true,
	}

	centerX := x + width/2
	centerY := y + height/2

	return centerX, centerY, screen
}

func (w *linuxWebviewWindow) destroy() {
	w.parent.markAsDestroyed()
	if w.gtkmenu != nil {
		// GTK4: Different menu destruction
		w.gtkmenu = nil
	}
	w.releaseWebview()
	C.gtk_window_destroy(w.gtkWindow())
}

func (w *linuxWebviewWindow) fullscreen() {
	C.gtk_window_fullscreen(w.gtkWindow())
}

func (w *linuxWebviewWindow) getCurrentMonitor() *C.GdkMonitor {
	display := C.gtk_widget_get_display(w.gtkWidget())
	surface := C.gtk_native_get_surface((*C.GtkNative)(unsafe.Pointer(w.gtkWindow())))
	if surface != nil {
		monitor := C.gdk_display_get_monitor_at_surface(display, surface)
		if monitor != nil {
			return monitor
		}
	}
	return nil
}

func (w *linuxWebviewWindow) getScreen() (*Screen, error) {
	monitor := w.getCurrentMonitor()
	if monitor == nil {
		return nil, fmt.Errorf("no monitor found")
	}
	name := C.gdk_monitor_get_model(monitor)
	var geometry C.GdkRectangle
	C.gdk_monitor_get_geometry(monitor, &geometry)
	// Use gdk_monitor_get_scale (GTK 4.14+) for fractional scaling support
	scaleFactor := float64(C.gdk_monitor_get_scale(monitor))

	// GTK4's gdk_monitor_get_geometry returns logical (DIP) coordinates.
	// PhysicalBounds needs physical pixel dimensions for proper DPI scaling.
	x := int(geometry.x)
	y := int(geometry.y)
	width := int(geometry.width)
	height := int(geometry.height)

	return &Screen{
		ID:          fmt.Sprintf("%d", w.id),
		Name:        C.GoString(name),
		ScaleFactor: float32(scaleFactor),
		X:           x,
		Y:           y,
		Size: Size{
			Height: height,
			Width:  width,
		},
		Bounds: Rect{
			X:      x,
			Y:      y,
			Height: height,
			Width:  width,
		},
		WorkArea: Rect{
			X:      x,
			Y:      y,
			Height: height,
			Width:  width,
		},
		PhysicalBounds: Rect{
			X:      int(float64(x) * scaleFactor),
			Y:      int(float64(y) * scaleFactor),
			Height: int(float64(height) * scaleFactor),
			Width:  int(float64(width) * scaleFactor),
		},
		PhysicalWorkArea: Rect{
			X:      int(float64(x) * scaleFactor),
			Y:      int(float64(y) * scaleFactor),
			Height: int(float64(height) * scaleFactor),
			Width:  int(float64(width) * scaleFactor),
		},
		IsPrimary: false,
		Rotation:  0.0,
	}, nil
}

func (w *linuxWebviewWindow) getCurrentMonitorGeometry() (x int, y int, width int, height int, scaleFactor float64) {
	monitor := w.getCurrentMonitor()
	if monitor == nil {
		// A hidden or not-yet-mapped window has no surface, so it has no
		// monitor. Use the primary monitor so Center works before it maps.
		screen, err := getPrimaryScreen()
		if err != nil {
			return -1, -1, -1, -1, 1
		}
		return screen.X, screen.Y, screen.Size.Width, screen.Size.Height, float64(screen.ScaleFactor)
	}
	var result C.GdkRectangle
	C.gdk_monitor_get_geometry(monitor, &result)
	// Use gdk_monitor_get_scale (GTK 4.14+) for fractional scaling support
	scaleFactor = float64(C.gdk_monitor_get_scale(monitor))
	return int(result.x), int(result.y), int(result.width), int(result.height), scaleFactor
}

func (w *linuxWebviewWindow) size() (int, int) {
	width := int(C.gtk_widget_get_width(w.gtkWidget()))
	height := int(C.gtk_widget_get_height(w.gtkWidget()))
	if width > 0 && height > 0 {
		return width, height
	}

	var defaultWidth, defaultHeight C.int
	C.gtk_window_get_default_size(w.gtkWindow(), &defaultWidth, &defaultHeight)
	return int(defaultWidth), int(defaultHeight)
}

func (w *linuxWebviewWindow) relativePosition() (int, int) {
	x, y := w.position()
	monitor := w.getCurrentMonitor()
	if monitor == nil {
		return x, y
	}
	var geometry C.GdkRectangle
	C.gdk_monitor_get_geometry(monitor, &geometry)
	return x - int(geometry.x), y - int(geometry.y)
}

func (w *linuxWebviewWindow) gtkWidget() *C.GtkWidget {
	return (*C.GtkWidget)(w.window)
}

func (w *linuxWebviewWindow) windowHide() {
	C.gtk_widget_set_visible(w.gtkWidget(), C.gboolean(0))
}

func (w *linuxWebviewWindow) isFullscreen() bool {
	return C.gtk_window_is_fullscreen(w.gtkWindow()) != 0
}

func (w *linuxWebviewWindow) isFocused() bool {
	return C.gtk_window_is_active(w.gtkWindow()) != 0
}

func (w *linuxWebviewWindow) isMaximised() bool {
	return C.gtk_window_is_maximized(w.gtkWindow()) != 0 && !w.isFullscreen()
}

func (w *linuxWebviewWindow) isMinimised() bool {
	surface := C.gtk_native_get_surface((*C.GtkNative)(unsafe.Pointer(w.gtkWindow())))
	if surface == nil {
		return false
	}
	state := C.gdk_toplevel_get_state((*C.GdkToplevel)(unsafe.Pointer(surface)))
	return state&C.GDK_TOPLEVEL_STATE_MINIMIZED != 0
}

// widgetIsVisible reports whether a GTK widget is mapped and visible.
func widgetIsVisible(widget pointer) bool {
	return C.gtk_widget_is_visible((*C.GtkWidget)(widget)) != 0
}

func (w *linuxWebviewWindow) maximise() {
	C.gtk_window_maximize(w.gtkWindow())
}

func (w *linuxWebviewWindow) minimise() {
	C.gtk_window_minimize(w.gtkWindow())
}

// setWindowMenuActions shadows the shared app actions when a window has no menu.
func setWindowMenuActions(window pointer, enabled bool) {
	if enabled {
		C.attach_action_group_to_widget((*C.GtkWidget)(window))
		return
	}
	group := C.g_simple_action_group_new()
	name := C.CString("app")
	defer C.free(unsafe.Pointer(name))
	C.gtk_widget_insert_action_group((*C.GtkWidget)(window), name, (*C.GActionGroup)(unsafe.Pointer(group)))
	C.g_object_unref(C.gpointer(group))
}

func windowNew(application pointer, menu pointer, menuStyle LinuxMenuStyle, windowId uint, gpuPolicy WebviewGpuPolicy) (window, webview, vbox, menubar pointer) {
	return windowNewContent(application, menu, menuStyle, windowId, gpuPolicy, false)
}

func windowNewContent(application pointer, menu pointer, menuStyle LinuxMenuStyle, windowId uint, gpuPolicy WebviewGpuPolicy, native bool) (window, webview, vbox, menubar pointer) {
	window = pointer(C.gtk_application_window_new((*C.GtkApplication)(application)))
	C.g_object_ref_sink(C.gpointer(window))

	C.attach_action_group_to_widget((*C.GtkWidget)(window))

	if !native {
		webview = windowNewWebview(windowId, gpuPolicy)
	} else {
		C.dispatchOnMainThreadAtDefaultPriority()
	}
	vbox = pointer(C.gtk_box_new(C.GTK_ORIENTATION_VERTICAL, 0))
	name := C.CString("webview-box")
	defer C.free(unsafe.Pointer(name))
	C.gtk_widget_set_name((*C.GtkWidget)(vbox), name)

	C.gtk_window_set_child((*C.GtkWindow)(window), (*C.GtkWidget)(vbox))

	if menu != nil {
		menubar = windowAttachMenuBar(window, vbox, menu, menuStyle)
	}

	if webview != nil {
		C.gtk_box_append((*C.GtkBox)(vbox), (*C.GtkWidget)(webview))
		C.gtk_widget_set_vexpand((*C.GtkWidget)(webview), C.gboolean(1))
		C.gtk_widget_set_hexpand((*C.GtkWidget)(webview), C.gboolean(1))
	}
	return
}

// windowAttachMenuBar shows the GMenu model menu in the window: as the menu bar
// above the webview, or in the header bar for LinuxMenuStylePrimaryMenu. It
// returns the widget windowDetachMenuBar takes back.
func windowAttachMenuBar(window, vbox, menu pointer, menuStyle LinuxMenuStyle) pointer {
	switch menuStyle {
	case LinuxMenuStylePrimaryMenu:
		headerBar := C.create_header_bar_with_menu((*C.GMenu)(menu))
		C.gtk_window_set_titlebar((*C.GtkWindow)(window), headerBar)
		return pointer(headerBar)
	default:
		menuBar := C.create_menu_bar_from_model((*C.GMenu)(menu))
		C.gtk_box_prepend((*C.GtkBox)(vbox), menuBar)
		return pointer(menuBar)
	}
}

// unregisterMenuItemAccelerator removes the accelerator registered for the
// item's action, so the action no longer fires from the keyboard.
func unregisterMenuItemAccelerator(itemId uint) {
	actionName, ok := lookupActionName(itemId)
	if !ok {
		return
	}
	app := getNativeApplication()
	if app == nil || app.application == nil {
		return
	}
	cAction := C.CString("app." + actionName)
	defer C.free(unsafe.Pointer(cAction))
	none := []*C.gchar{nil}
	C.gtk_application_set_accels_for_action((*C.GtkApplication)(app.application), (*C.gchar)(unsafe.Pointer(cAction)), &none[0])
}

func windowNewWebview(parentId uint, gpuPolicy WebviewGpuPolicy) pointer {
	warnIfWebKitSandboxBlocked(globalApplication)
	c := NewCalloc()
	defer c.Free()
	manager := C.webkit_user_content_manager_new()
	linuxBlobBodyShimSource := C.CString(linuxBlobBodyFetchShimJS)
	linuxBlobBodyShim := C.webkit_user_script_new(
		linuxBlobBodyShimSource,
		C.WEBKIT_USER_CONTENT_INJECT_ALL_FRAMES,
		C.WEBKIT_USER_SCRIPT_INJECT_AT_DOCUMENT_START,
		nil,
		nil,
	)
	C.webkit_user_content_manager_add_script(manager, linuxBlobBodyShim)
	C.webkit_user_script_unref(linuxBlobBodyShim)
	C.free(unsafe.Pointer(linuxBlobBodyShimSource))
	// Drop reserved wails: messages posted from child frames (GHSA-2p5f-2gx8-mh8m).
	childFrameGuardSource := C.CString(linuxChildFrameGuardJS)
	childFrameGuard := C.webkit_user_script_new(
		childFrameGuardSource,
		C.WEBKIT_USER_CONTENT_INJECT_ALL_FRAMES,
		C.WEBKIT_USER_SCRIPT_INJECT_AT_DOCUMENT_START,
		nil,
		nil,
	)
	C.webkit_user_content_manager_add_script(manager, childFrameGuard)
	C.webkit_user_script_unref(childFrameGuard)
	C.free(unsafe.Pointer(childFrameGuardSource))
	// WebKitGTK 6.0: register_script_message_handler signature changed
	C.webkit_user_content_manager_register_script_message_handler(manager, c.String("external"), nil)

	// WebKitGTK 6.0: Create network session first
	networkSession := C.webkit_network_session_get_default()

	// Create web view with settings
	settings := C.webkit_settings_new()
	// WebKitGTK 6.0: webkit_web_view_new_with_user_content_manager() was removed
	// Use create_webview_with_user_content_manager() helper instead
	webView := C.create_webview_with_user_content_manager(manager)

	C.save_webview_to_content_manager(unsafe.Pointer(manager), unsafe.Pointer(webView))
	C.save_window_id(unsafe.Pointer(webView), C.uint(parentId))
	C.save_window_id(unsafe.Pointer(manager), C.uint(parentId))

	// GPU policy
	// WebKitGTK 6.0: WEBKIT_HARDWARE_ACCELERATION_POLICY_ON_DEMAND was removed
	// Only ALWAYS and NEVER are available
	switch gpuPolicy {
	case WebviewGpuPolicyNever:
		C.webkit_settings_set_hardware_acceleration_policy(settings, C.WEBKIT_HARDWARE_ACCELERATION_POLICY_NEVER)
	case WebviewGpuPolicyAlways:
		C.webkit_settings_set_hardware_acceleration_policy(settings, C.WEBKIT_HARDWARE_ACCELERATION_POLICY_ALWAYS)
	default:
		// Default to ALWAYS (was ON_DEMAND in older WebKitGTK)
		C.webkit_settings_set_hardware_acceleration_policy(settings, C.WEBKIT_HARDWARE_ACCELERATION_POLICY_ALWAYS)
	}

	C.webkit_web_view_set_settings(C.webkit_web_view((*C.GtkWidget)(webView)), settings)

	// Register URI scheme handler
	registerURIScheme.Do(func() {
		webContext := C.webkit_web_view_get_context(C.webkit_web_view((*C.GtkWidget)(webView)))
		cScheme := C.CString("wails")
		defer C.free(unsafe.Pointer(cScheme))
		C.webkit_web_context_register_uri_scheme(webContext, cScheme,
			(*[0]byte)(C.onProcessRequest), nil, nil)
	})

	// Start the periodic signal-handler fix now that a WebView exists and JSC
	// can actually initialise. Anchoring to first webview creation (not appNew)
	// ensures the 5s window covers the JSC lazy-init race window.
	fixSignalHandlers.Do(func() {
		C.install_signal_handlers()
		C.schedule_signal_handler_fix()
	})

	_ = networkSession
	return pointer(webView)
}

func gtkBool(b bool) C.gboolean {
	if b {
		return C.gboolean(1)
	}
	return C.gboolean(0)
}

func (w *linuxWebviewWindow) gtkWindow() *C.GtkWindow {
	return (*C.GtkWindow)(w.window)
}

func (w *linuxWebviewWindow) webKitWebView() *C.WebKitWebView {
	return C.webkit_web_view((*C.GtkWidget)(w.webview))
}

func (w *linuxWebviewWindow) present() {
	C.gtk_window_present(w.gtkWindow())
	w.applyPendingPosition()
}

func (w *linuxWebviewWindow) setTitle(title string) {
	// Set unconditionally, frameless included: gtk_window_set_title writes the
	// WM_NAME/_NET_WM_NAME hints that taskbars and window switchers label the
	// window with, it does not draw a titlebar. Decorations are governed
	// separately, by gtk_window_set_decorated.
	cTitle := C.CString(title)
	C.gtk_window_set_title(w.gtkWindow(), cTitle)
	C.free(unsafe.Pointer(cTitle))
}

func (w *linuxWebviewWindow) setSize(width, height int) {
	C.gtk_window_set_default_size(w.gtkWindow(), C.int(width), C.int(height))
}

// windowClearBackground lets what is behind a window show through where its content
// draws nothing. GTK4 does this with style, not a visual.
func windowClearBackground(window pointer) {
	C.window_clear_background((*C.GtkWindow)(window))
}

// naturalHeight is how tall a widget wants to be.
func naturalHeight(widget pointer) int {
	var natural C.int
	C.gtk_widget_measure((*C.GtkWidget)(widget), C.GTK_ORIENTATION_VERTICAL, -1, nil, &natural, nil, nil)
	return int(natural)
}

func (w *linuxWebviewWindow) setDefaultSize(width int, height int) {
	C.gtk_window_set_default_size(w.gtkWindow(), C.int(width), C.int(height))
}

func (w *linuxWebviewWindow) setResizable(resizable bool) {
	C.gtk_window_set_resizable(w.gtkWindow(), gtkBool(resizable))
	w.execJS(fmt.Sprintf("if(window._wails&&window._wails.setResizable)window._wails.setResizable(%v);", resizable))
}

func (w *linuxWebviewWindow) move(x, y int) {
	if w.window == nilPointer {
		return
	}
	// GTK4 has no gtk_window_move on Wayland or before the window surface
	// exists. A position set on a hidden or not-yet-mapped window must wait
	// until the window is shown. The C-side GDK_IS_X11_DISPLAY check handles
	// X11 vs Wayland correctly, including XWayland and GDK_BACKEND=x11.
	if !widgetIsVisible(w.window) {
		w.pendingX, w.pendingY = x, y
		w.hasPendingPosition = true
		return
	}
	w.hasPendingPosition = false
	C.window_move_x11(w.gtkWindow(), C.int(x), C.int(y))
}

// applyPendingPosition moves the window to the position stored by move() while
// the window was hidden. The show paths call it after gtk_window_present, so
// the move reaches the window manager after the map request.
func (w *linuxWebviewWindow) applyPendingPosition() {
	if !w.hasPendingPosition || w.window == nilPointer || w.parent.isDestroyed() {
		return
	}
	x, y := w.pendingX, w.pendingY
	w.hasPendingPosition = false
	C.window_move_x11(w.gtkWindow(), C.int(x), C.int(y))
}

func (w *linuxWebviewWindow) position() (int, int) {
	// C-side GDK_IS_X11_DISPLAY check handles X11 vs Wayland correctly,
	// returning 0,0 on non-X11 displays.
	var x, y C.int
	C.window_get_position_x11(w.gtkWindow(), &x, &y)
	return int(x), int(y)
}

func (w *linuxWebviewWindow) unfullscreen() {
	C.gtk_window_unfullscreen(w.gtkWindow())
	w.unmaximise()
}

func (w *linuxWebviewWindow) unmaximise() {
	C.gtk_window_unmaximize(w.gtkWindow())
}

func (w *linuxWebviewWindow) showInactive() {
	C.window_show_inactive(w.gtkWindow())
}

func (w *linuxWebviewWindow) windowShow() {
	if w.gtkWidget() == nil {
		return
	}
	C.gtk_window_present(w.gtkWindow())
	// Re-apply always-on-top state now that the surface exists.
	C.window_apply_pending_always_on_top(w.gtkWindow())
	w.applyPendingPosition()
}

func (w *linuxWebviewWindow) setAlwaysOnTop(alwaysOnTop bool) {
	// X11 only: uses _NET_WM_STATE_ABOVE. No-op on Wayland (no standard protocol).
	C.window_set_always_on_top(w.gtkWindow(), gtkBool(alwaysOnTop))
}

func (w *linuxWebviewWindow) setBorderless(borderless bool) {
	C.gtk_window_set_decorated(w.gtkWindow(), gtkBool(!borderless))
}

func (w *linuxWebviewWindow) setFrameless(frameless bool) {
	C.gtk_window_set_decorated(w.gtkWindow(), gtkBool(!frameless))

	className := C.CString(framelessWindowClass)
	defer C.free(unsafe.Pointer(className))

	if frameless {
		display := C.gdk_display_get_default()
		if display != nil {
			framelessWindowCSS.Do(func() {
				provider := C.gtk_css_provider_new()
				css := C.CString("." + framelessWindowClass + " { border-radius: 0; }")
				defer C.free(unsafe.Pointer(css))

				C.gtk_css_provider_load_from_string(provider, css)
				C.gtk_style_context_add_provider_for_display(
					display,
					(*C.GtkStyleProvider)(unsafe.Pointer(provider)),
					C.GTK_STYLE_PROVIDER_PRIORITY_APPLICATION,
				)
				C.g_object_unref(C.gpointer(provider))
			})

			C.gtk_widget_add_css_class(w.gtkWidget(), className)
		}
	} else {
		C.gtk_widget_remove_css_class(w.gtkWidget(), className)
	}

	w.execJS(fmt.Sprintf("if(window._wails&&window._wails.flags)window._wails.flags.frameless=%v;", frameless))
}

func (w *linuxWebviewWindow) setTransparent() {
	display := C.gdk_display_get_default()
	if display == nil {
		return
	}
	transparentWindowCSS.Do(func() {
		provider := C.gtk_css_provider_new()
		css := C.CString("window.wails-transparent { background: transparent; }")
		defer C.free(unsafe.Pointer(css))
		C.gtk_css_provider_load_from_string(provider, css)
		C.gtk_style_context_add_provider_for_display(display, (*C.GtkStyleProvider)(unsafe.Pointer(provider)), C.GTK_STYLE_PROVIDER_PRIORITY_APPLICATION)
		C.g_object_unref(C.gpointer(provider))
	})
	className := C.CString("wails-transparent")
	defer C.free(unsafe.Pointer(className))
	C.gtk_widget_add_css_class(w.gtkWidget(), className)
}

var transparentWindowCSS sync.Once

func (w *linuxWebviewWindow) setBackgroundColour(colour RGBA) {
	rgba := C.GdkRGBA{C.float(colour.Red) / 255.0, C.float(colour.Green) / 255.0, C.float(colour.Blue) / 255.0, C.float(colour.Alpha) / 255.0}
	C.webkit_web_view_set_background_color(w.webKitWebView(), &rgba)
}

func (w *linuxWebviewWindow) startDrag() error {
	C.beginWindowDrag(
		w.gtkWindow(),
		C.int(w.drag.MouseButton),
		C.double(w.drag.XRoot),
		C.double(w.drag.YRoot),
		C.guint32(w.drag.DragTime))
	return nil
}

// gdkSurfaceEdgeForBorder maps the border strings sent by the Wails runtime
// (as injected by drag.ts — "n-resize", "ne-resize", etc.) to the
// corresponding GdkSurfaceEdge value expected by gdk_toplevel_begin_resize.
// GdkSurfaceEdge in GTK4 uses the same numeric values as the GTK3
// GdkWindowEdge enum.
var gdkSurfaceEdgeForBorder = map[string]C.GdkSurfaceEdge{
	"n-resize":  C.GDK_SURFACE_EDGE_NORTH,
	"ne-resize": C.GDK_SURFACE_EDGE_NORTH_EAST,
	"e-resize":  C.GDK_SURFACE_EDGE_EAST,
	"se-resize": C.GDK_SURFACE_EDGE_SOUTH_EAST,
	"s-resize":  C.GDK_SURFACE_EDGE_SOUTH,
	"sw-resize": C.GDK_SURFACE_EDGE_SOUTH_WEST,
	"w-resize":  C.GDK_SURFACE_EDGE_WEST,
	"nw-resize": C.GDK_SURFACE_EDGE_NORTH_WEST,
}

func (w *linuxWebviewWindow) startResize(border string) error {
	edge, ok := gdkSurfaceEdgeForBorder[border]
	if !ok {
		return fmt.Errorf("unknown resize border: %q", border)
	}
	// Drag state (mouse button, root coords, timestamp) was captured by
	// the click gesture in the GTK4 controller and stored on w.drag.
	C.beginWindowResize(
		w.gtkWindow(),
		edge,
		C.int(w.drag.MouseButton),
		C.double(w.drag.XRoot),
		C.double(w.drag.YRoot),
		C.guint32(w.drag.DragTime))
	return nil
}

func (w *linuxWebviewWindow) getZoom() float64 {
	return float64(C.webkit_web_view_get_zoom_level(w.webKitWebView()))
}

func (w *linuxWebviewWindow) setZoom(zoom float64) {
	zoom, ok := zoomFactor(zoom, w.parent.options.Frameless)
	if !ok {
		return
	}
	C.webkit_web_view_set_zoom_level(w.webKitWebView(), C.gdouble(zoom))
}

func (w *linuxWebviewWindow) reload() {
	uri := C.CString("wails://")
	C.webkit_web_view_load_uri(w.webKitWebView(), uri)
	C.free(unsafe.Pointer(uri))
}

func (w *linuxWebviewWindow) setURL(uri string) {
	target := C.CString(uri)
	C.webkit_web_view_load_uri(w.webKitWebView(), target)
	C.free(unsafe.Pointer(target))
}

func (w *linuxWebviewWindow) setHTML(html string) {
	cHTML := C.CString(html)
	uri := C.CString("wails://")
	empty := C.CString("")
	defer C.free(unsafe.Pointer(cHTML))
	defer C.free(unsafe.Pointer(uri))
	defer C.free(unsafe.Pointer(empty))
	C.webkit_web_view_load_alternate_html(w.webKitWebView(), cHTML, uri, empty)
}

func (w *linuxWebviewWindow) setOpacity(opacity float64) {
	C.gtk_widget_set_opacity(w.gtkWidget(), C.double(opacity))
}

// executeEditingCommand is the native half of the editing commands
// (webview_window_linux_editing.go). GTK thread only.
func (w *linuxWebviewWindow) executeEditingCommand(command string) {
	value := C.CString(command)
	defer C.free(unsafe.Pointer(value))
	C.webkit_web_view_execute_editing_command(w.webKitWebView(), value)
}

func (w *linuxWebviewWindow) setupSignalHandlers(emit func(e events.WindowEventType)) {
	c := NewCalloc()
	defer c.Free()

	winID := C.uintptr_t(w.parent.ID())

	C.setupWindowEventControllers(w.gtkWindow(), (*C.GtkWidget)(w.webview), winID)
	if w.webview == nil {
		return
	}

	wv := unsafe.Pointer(w.webview)
	C.signal_connect(wv, c.String("load-changed"), C.handleLoadChanged, winID)
	C.signal_connect(wv, c.String("permission-request"), C.handlePermissionRequest, winID)

	contentManager := C.webkit_web_view_get_user_content_manager(w.webKitWebView())
	C.signal_connect(unsafe.Pointer(contentManager), c.String("script-message-received::external"), C.sendMessageToBackend, 0)
}

//export handleCloseRequest
func handleCloseRequest(window *C.GtkWindow, data C.uintptr_t) C.gboolean {
	processWindowEvent(C.uint(data), C.uint(events.Linux.WindowDeleteEvent))
	return C.gboolean(1)
}

//export handleSurfaceSizeChanged
func handleSurfaceSizeChanged(object *C.GObject, _ *C.GParamSpec, data C.uintptr_t) {
	windowId := uint(data)
	window, ok := globalApplication.Window.GetByID(windowId)
	if !ok || window == nil {
		return
	}

	lw := getLinuxWebviewWindow(window)
	if lw == nil {
		return
	}

	surface := (*C.GdkSurface)(unsafe.Pointer(object))
	width := int(C.gdk_surface_get_width(surface))
	height := int(C.gdk_surface_get_height(surface))
	if lw.lastWidth == width && lw.lastHeight == height {
		return
	}
	lw.lastWidth = width
	lw.lastHeight = height
	lw.resizeDebouncer(func() {
		processWindowEvent(C.uint(data), C.uint(events.Linux.WindowDidResize))
	})
}

//export handleSurfaceStateChanged
func handleSurfaceStateChanged(object *C.GObject, _ *C.GParamSpec, data C.uintptr_t) {
	windowID := uint(data)
	window, ok := globalApplication.Window.GetByID(windowID)
	if !ok || window == nil {
		return
	}

	lw := getLinuxWebviewWindow(window)
	if lw == nil {
		return
	}

	surface := (*C.GdkSurface)(unsafe.Pointer(object))
	state := C.gdk_toplevel_get_state((*C.GdkToplevel)(unsafe.Pointer(surface)))
	current := linuxWindowState{
		minimised:  state&C.GDK_TOPLEVEL_STATE_MINIMIZED != 0,
		maximised:  state&C.GDK_TOPLEVEL_STATE_MAXIMIZED != 0,
		fullscreen: state&C.GDK_TOPLEVEL_STATE_FULLSCREEN != 0,
	}
	stateEvents := changedLinuxWindowStateEvents(lw.windowState, current, lw.stateObserved)
	lw.windowState = current
	lw.stateObserved = true

	for _, eventType := range stateEvents {
		processWindowEvent(C.uint(data), C.uint(eventType))
	}
}

func (w *linuxWebviewWindow) fitFrameWhenShown() {
	C.window_notify_framed(w.gtkWindow(), C.uintptr_t(w.parent.id))
}

//export handleWindowFramed
func handleWindowFramed(data C.uintptr_t) { windowFramed(uint(data)) }

// windowX11Frame is the size of a mapped window's content, the size of that with the
// window manager's frame, and the work area of its monitor. Only X11 can tell.
func windowX11Frame(window pointer) (width, height, frameWidth, frameHeight int, workArea Rect, ok bool) {
	var w, h, fw, fh C.int
	var area C.GdkRectangle
	if C.window_x11_frame((*C.GtkWindow)(window), &w, &h, &fw, &fh, &area) == 0 {
		return 0, 0, 0, 0, Rect{}, false
	}
	return int(w), int(h), int(fw), int(fh), Rect{X: int(area.x), Y: int(area.y), Width: int(area.width), Height: int(area.height)}, true
}

//export handleFocusEnter
func handleFocusEnter(controller *C.GtkEventController, data C.uintptr_t) C.gboolean {
	processWindowEvent(C.uint(data), C.uint(events.Linux.WindowFocusIn))
	return C.gboolean(0)
}

//export handleFocusLeave
func handleFocusLeave(controller *C.GtkEventController, data C.uintptr_t) C.gboolean {
	processWindowEvent(C.uint(data), C.uint(events.Linux.WindowFocusOut))
	return C.gboolean(0)
}

//export handlePermissionRequest
func handlePermissionRequest(wv *C.WebKitWebView, request *C.WebKitPermissionRequest, data C.uintptr_t) C.gboolean {
	// WebKitGTK denies any permission request nobody handles, so without this
	// getUserMedia always fails with NotAllowedError. Honour the window's
	// Permissions for camera/microphone; leave every other request to WebKit's
	// default handling (deny).
	if C.is_user_media_permission_request(request) == 0 {
		return C.gboolean(0)
	}
	needAudio := C.is_user_media_for_audio(request) != 0
	needVideo := C.is_user_media_for_video(request) != 0
	if allowMediaCapture(uint(data), needAudio, needVideo) {
		C.webkit_permission_request_allow(request)
	} else {
		C.webkit_permission_request_deny(request)
	}
	return C.gboolean(1)
}

//export handleLoadChanged
func handleLoadChanged(wv *C.WebKitWebView, event C.WebKitLoadEvent, data C.uintptr_t) {
	switch event {
	case C.WEBKIT_LOAD_STARTED:
		processWindowEvent(C.uint(data), C.uint(events.Linux.WindowLoadStarted))
	case C.WEBKIT_LOAD_REDIRECTED:
		processWindowEvent(C.uint(data), C.uint(events.Linux.WindowLoadRedirected))
	case C.WEBKIT_LOAD_COMMITTED:
		processWindowEvent(C.uint(data), C.uint(events.Linux.WindowLoadCommitted))
	case C.WEBKIT_LOAD_FINISHED:
		// JSC is guaranteed to have initialised by page-load completion, so
		// re-apply SA_ONSTACK now to cover any handlers it installed during load.
		C.install_signal_handlers()
		processWindowEvent(C.uint(data), C.uint(events.Linux.WindowLoadFinished))
	}
}

//export handleButtonPressed
func handleButtonPressed(gesture *C.GtkGestureClick, nPress C.gint, x C.gdouble, y C.gdouble, data C.uintptr_t) {
	windowId := uint(data)
	window, ok := globalApplication.Window.GetByID(windowId)
	if !ok || window == nil {
		return
	}

	lw := getLinuxWebviewWindow(window)
	if lw == nil {
		return
	}

	button := C.gtk_gesture_single_get_current_button((*C.GtkGestureSingle)(unsafe.Pointer(gesture)))
	lw.drag.MouseButton = uint(button)
	lw.drag.XRoot = int(x)
	lw.drag.YRoot = int(y)
	lw.drag.DragTime = uint32(C.GDK_CURRENT_TIME)
}

//export handleButtonReleased
func handleButtonReleased(gesture *C.GtkGestureClick, nPress C.gint, x C.gdouble, y C.gdouble, data C.uintptr_t) {
	windowId := uint(data)
	window, ok := globalApplication.Window.GetByID(windowId)
	if !ok || window == nil {
		return
	}

	lw := getLinuxWebviewWindow(window)
	if lw == nil {
		return
	}

	button := C.gtk_gesture_single_get_current_button((*C.GtkGestureSingle)(unsafe.Pointer(gesture)))
	lw.endDrag(uint(button), int(x), int(y))
}

//export handleKeyPressed
func handleKeyPressed(controller *C.GtkEventControllerKey, keyval C.guint, keycode C.guint, state C.GdkModifierType, data C.uintptr_t) C.gboolean {
	windowID := uint(data)

	modifiers := uint(state)
	var acc accelerator

	if modifiers&C.GDK_SHIFT_MASK != 0 {
		acc.Modifiers = append(acc.Modifiers, ShiftKey)
	}
	if modifiers&C.GDK_CONTROL_MASK != 0 {
		acc.Modifiers = append(acc.Modifiers, ControlKey)
	}
	if modifiers&C.GDK_ALT_MASK != 0 {
		acc.Modifiers = append(acc.Modifiers, OptionOrAltKey)
	}
	if modifiers&C.GDK_SUPER_MASK != 0 {
		acc.Modifiers = append(acc.Modifiers, SuperKey)
	}

	keyString, ok := VirtualKeyCodes[uint(keyval)]
	if !ok {
		return C.gboolean(0)
	}
	acc.Key = keyString

	windowKeyEvents <- &windowKeyEvent{
		windowId:          windowID,
		acceleratorString: acc.String(),
	}

	return C.gboolean(0)
}

//export onDropEnter
func onDropEnter(data C.uintptr_t) {
	windowId := uint(data)
	targetWindow, ok := globalApplication.Window.GetByID(windowId)
	if !ok || targetWindow == nil {
		return
	}
	if w, ok := targetWindow.(*WebviewWindow); ok {
		w.HandleDragEnter()
	}
}

//export onDropLeave
func onDropLeave(data C.uintptr_t) {
	windowId := uint(data)
	targetWindow, ok := globalApplication.Window.GetByID(windowId)
	if !ok || targetWindow == nil {
		return
	}
	if w, ok := targetWindow.(*WebviewWindow); ok {
		w.HandleDragLeave()
	}
}

//export onDropMotion
func onDropMotion(x C.gint, y C.gint, data C.uintptr_t) {
	windowId := uint(data)
	targetWindow, ok := globalApplication.Window.GetByID(windowId)
	if !ok || targetWindow == nil {
		return
	}
	if w, ok := targetWindow.(*WebviewWindow); ok {
		w.HandleDragOver(int(x), int(y))
	}
}

//export onDropFiles
func onDropFiles(paths **C.char, x C.gint, y C.gint, data C.uintptr_t) {
	windowId := uint(data)
	targetWindow, ok := globalApplication.Window.GetByID(windowId)
	if !ok || targetWindow == nil {
		return
	}

	offset := unsafe.Sizeof(uintptr(0))
	var filenames []string
	for *paths != nil {
		filenames = append(filenames, C.GoString(*paths))
		paths = (**C.char)(unsafe.Pointer(uintptr(unsafe.Pointer(paths)) + offset))
	}

	targetWindow.InitiateFrontendDropProcessing(filenames, int(x), int(y))
}

//export processWindowEvent
func processWindowEvent(windowID C.uint, eventID C.uint) {
	windowEvents <- &windowEvent{
		WindowID: uint(windowID),
		EventID:  uint(eventID),
	}
}

//export onProcessRequest
func onProcessRequest(request *C.WebKitURISchemeRequest, data C.uintptr_t) {
	webView := C.webkit_uri_scheme_request_get_web_view(request)
	windowId := uint(C.get_window_id(unsafe.Pointer(webView)))
	webviewRequests <- &webViewAssetRequest{
		Request:  webview.NewRequest(unsafe.Pointer(request)),
		windowId: windowId,
		windowName: func() string {
			if window, ok := globalApplication.Window.GetByID(windowId); ok {
				return window.Name()
			}
			return ""
		}(),
	}
}

// WebKitGTK 6.0: callback now receives JSCValue directly instead of WebKitJavascriptResult
//
//export sendMessageToBackend
func sendMessageToBackend(contentManager *C.WebKitUserContentManager, value *C.JSCValue,
	data unsafe.Pointer) {

	// Get the windowID from the contentManager
	thisWindowID := uint(C.get_window_id(unsafe.Pointer(contentManager)))

	webView := C.get_webview_from_content_manager(unsafe.Pointer(contentManager))
	var origin string
	if webView != nil {
		currentUri := C.webkit_web_view_get_uri(webView)
		if currentUri != nil {
			uri := C.g_strdup(currentUri)
			defer C.g_free(C.gpointer(uri))
			origin = C.GoString(uri)
		}
	}

	// WebKitGTK 6.0: JSCValue is passed directly, no need for webkit_javascript_result_get_js_value
	message := C.jsc_value_to_string(value)
	msg := C.GoString(message)
	defer C.g_free(C.gpointer(message))
	windowMessageBuffer <- &windowMessage{
		windowId: thisWindowID,
		message:  msg,
		originInfo: &OriginInfo{
			Origin: origin,
		},
	}
}

// ============================================================================
// GTK4 Dialog System - Go wrapper functions
// ============================================================================

// Dialog request tracking
var (
	dialogRequestCounter uint32
	dialogRequestMutex   sync.Mutex
	fileDialogCallbacks  = make(map[uint]chan string)
	alertDialogCallbacks = make(map[uint]chan int)
)

//export fileDialogCallback
func fileDialogCallback(requestID C.uint, files **C.char, count C.int, cancelled C.gboolean) {
	dialogRequestMutex.Lock()
	ch, ok := fileDialogCallbacks[uint(requestID)]
	if ok {
		delete(fileDialogCallbacks, uint(requestID))
	}
	dialogRequestMutex.Unlock()

	if !ok {
		return
	}

	if cancelled != 0 {
		close(ch)
		return
	}

	// Copy the C strings before this callback returns: the caller frees them.
	var paths []string
	if count > 0 && files != nil {
		slice := unsafe.Slice(files, int(count))
		for _, cstr := range slice {
			if cstr != nil {
				paths = append(paths, C.GoString(cstr))
			}
		}
	}

	// Deliver from a goroutine: this callback runs on the GTK main thread and
	// the result channel has a fixed buffer, so sending inline would block the
	// main loop (deadlocking the app) once a selection exceeds the buffer.
	go func() {
		for _, path := range paths {
			ch <- path
		}
		close(ch)
	}()
}

//export alertDialogCallback
func alertDialogCallback(requestID C.uint, buttonIndex C.int) {
	dialogRequestMutex.Lock()
	ch, ok := alertDialogCallbacks[uint(requestID)]
	if ok {
		delete(alertDialogCallbacks, uint(requestID))
	}
	dialogRequestMutex.Unlock()

	if !ok {
		return
	}

	ch <- int(buttonIndex)
	close(ch)
}

func runChooserDialog(window pointer, allowMultiple, createFolders, showHidden bool, currentFolder, currentName, title string, action int, acceptLabel string, filters []FileFilter) (chan string, error) {
	requestID := nextDialogRequestID()
	resultChan := make(chan string, 100)

	dialogRequestMutex.Lock()
	fileDialogCallbacks[requestID] = resultChan
	dialogRequestMutex.Unlock()

	InvokeAsync(func() {
		cTitle := C.CString(title)
		defer C.free(unsafe.Pointer(cTitle))

		dialog := C.create_file_dialog(cTitle)

		// Create filter list if we have filters
		if len(filters) > 0 {
			filterStore := C.g_list_store_new(C.gtk_file_filter_get_type())
			defer C.g_object_unref(C.gpointer(filterStore))

			for _, filter := range filters {
				cName := C.CString(filter.DisplayName)
				cPattern := C.CString(filter.Pattern)
				C.add_file_filter(dialog, filterStore, cName, cPattern)
				C.free(unsafe.Pointer(cName))
				C.free(unsafe.Pointer(cPattern))
			}
			C.set_file_dialog_filters(dialog, filterStore)
		}

		if currentName != "" {
			cName := C.CString(currentName)
			C.gtk_file_dialog_set_initial_name(dialog, cName)
			C.free(unsafe.Pointer(cName))
		}

		if currentFolder != "" {
			cFolder := C.CString(currentFolder)
			file := C.g_file_new_for_path(cFolder)
			C.gtk_file_dialog_set_initial_folder(dialog, file)
			C.g_object_unref(C.gpointer(file))
			C.free(unsafe.Pointer(cFolder))
		}

		if acceptLabel != "" {
			cLabel := C.CString(acceptLabel)
			C.gtk_file_dialog_set_accept_label(dialog, cLabel)
			C.free(unsafe.Pointer(cLabel))
		}

		var parent *C.GtkWindow
		if window != nil {
			parent = (*C.GtkWindow)(window)
		}

		isFolder := action == 2
		isSave := action == 1

		if isSave {
			C.show_save_file_dialog(parent, dialog, C.uint(requestID))
		} else {
			C.show_open_file_dialog(parent, dialog, C.uint(requestID), gtkBool(allowMultiple), gtkBool(isFolder))
		}
	})

	return resultChan, nil
}

func runQuestionDialog(parent pointer, options *MessageDialog) int {
	requestID := nextDialogRequestID()
	resultChan := make(chan int, 1)

	dialogRequestMutex.Lock()
	alertDialogCallbacks[requestID] = resultChan
	dialogRequestMutex.Unlock()

	InvokeAsync(func() {
		cHeading := C.CString(options.Title)
		defer C.free(unsafe.Pointer(cHeading))

		var cBody *C.char
		if options.Message != "" {
			cBody = C.CString(options.Message)
			defer C.free(unsafe.Pointer(cBody))
		}

		var cIconName *C.char
		var iconData *C.uchar
		var iconDataLen C.int
		if len(options.Icon) > 0 {
			iconData = (*C.uchar)(unsafe.Pointer(&options.Icon[0]))
			iconDataLen = C.int(len(options.Icon))
		} else {
			iconName := dialogTypeToIconName(options.DialogType)
			if iconName != "" {
				cIconName = C.CString(iconName)
				defer C.free(unsafe.Pointer(cIconName))
			}
		}

		buttons := options.Buttons
		if len(buttons) == 0 {
			buttons = []*Button{{Label: "OK", IsDefault: true}}
		}

		buttonLabels := make([]*C.char, len(buttons)+1)
		for i, btn := range buttons {
			buttonLabels[i] = C.CString(btn.Label)
		}
		buttonLabels[len(buttons)] = nil

		defer func() {
			for _, label := range buttonLabels[:len(buttons)] {
				C.free(unsafe.Pointer(label))
			}
		}()

		defaultButton := -1
		cancelButton := -1
		destructiveButton := -1
		for i, btn := range buttons {
			if btn.IsDefault {
				defaultButton = i
			}
			if btn.IsCancel {
				cancelButton = i
			}
		}

		if options.DialogType == ErrorDialogType || options.DialogType == WarningDialogType {
			if defaultButton >= 0 && !buttons[defaultButton].IsCancel {
				destructiveButton = defaultButton
				defaultButton = -1
			}
		}

		var parentWindow *C.GtkWindow
		if parent != nil {
			parentWindow = (*C.GtkWindow)(parent)
		}

		C.show_message_dialog(
			parentWindow,
			cHeading,
			cBody,
			cIconName,
			iconData,
			iconDataLen,
			(**C.char)(unsafe.Pointer(&buttonLabels[0])),
			C.int(len(buttons)),
			C.int(defaultButton),
			C.int(cancelButton),
			C.int(destructiveButton),
			C.uint(requestID),
		)
	})

	// Wait for result
	result := <-resultChan
	return result
}

func getPrimaryScreen() (*Screen, error) {
	display := C.gdk_display_get_default()
	monitors := C.gdk_display_get_monitors(display)
	if monitors == nil || C.g_list_model_get_n_items(monitors) == 0 {
		return nil, fmt.Errorf("no monitors found")
	}
	screen := getScreenByIndex(display, primaryMonitorIndex(display))
	if screen == nil {
		return nil, fmt.Errorf("failed to get primary monitor")
	}
	return screen, nil
}

// primaryMonitorIndex is the place of the primary monitor in GDK's list. GDK
// does not move it to the front if the user makes another monitor primary. Only
// X11 has a primary monitor; elsewhere the first one counts.
func primaryMonitorIndex(display *C.GdkDisplay) int {
	primary := C.primary_monitor_x11(display)
	if primary == nil {
		return 0
	}
	monitors := C.gdk_display_get_monitors(display)
	for i := range int(C.g_list_model_get_n_items(monitors)) {
		monitor := C.g_list_model_get_item(monitors, C.guint(i))
		C.g_object_unref(monitor)
		if (*C.GdkMonitor)(monitor) == primary {
			return i
		}
	}
	return 0
}

func openDevTools(wv pointer) {
	inspector := C.webkit_web_view_get_inspector((*C.WebKitWebView)(wv))
	C.webkit_web_inspector_show(inspector)
}

func enableDevTools(wv pointer) {
	settings := C.webkit_web_view_get_settings((*C.WebKitWebView)(wv))
	enabled := C.webkit_settings_get_enable_developer_extras(settings)
	if enabled == 0 {
		C.webkit_settings_set_enable_developer_extras(settings, C.gboolean(1))
	} else {
		C.webkit_settings_set_enable_developer_extras(settings, C.gboolean(0))
	}
}

var _ = time.Now
var _ = events.Linux
var _ = strings.TrimSpace

// nativeWindowPointer converts a window's native handle to a dialog parent.
func nativeWindowPointer(native unsafe.Pointer) pointer {
	return pointer(native)
}

// gMenuAppendItem appends item to the GMenu (or GMenu section) menu.
func gMenuAppendItem(menu, item pointer) {
	C.g_menu_append_item((*C.GMenu)(menu), (*C.GMenuItem)(item))
}

// windowPresent raises and focuses a GTK window.
func windowPresent(window pointer) {
	C.gtk_window_present((*C.GtkWindow)(window))
}

// gApplicationQuit asks a GApplication to quit its main loop.
func gApplicationQuit(application pointer) {
	C.g_application_quit((*C.GApplication)(application))
}

// gMenuItemSetSubmenu attaches the GMenu menu as the submenu of item.
func gMenuItemSetSubmenu(item, menu pointer) {
	C.g_menu_item_set_submenu((*C.GMenuItem)(item), (*C.GMenuModel)(menu))
}

// windowSetTitlebar sets the titlebar widget of a GtkWindow. nilPointer clears it.
func windowSetTitlebar(window, titlebar pointer) {
	C.gtk_window_set_titlebar((*C.GtkWindow)(window), (*C.GtkWidget)(titlebar))
}

// gtkWidgetUnparent detaches a widget from its parent.
func gtkWidgetUnparent(widget pointer) {
	C.gtk_widget_unparent((*C.GtkWidget)(widget))
}

// widgetSetSizeRequest sets the minimum size request of a widget.
func widgetSetSizeRequest(widget pointer, width, height int) {
	C.gtk_widget_set_size_request((*C.GtkWidget)(widget), C.int(width), C.int(height))
}

// setWindowMaxSize sets the maximum size of a GtkWindow.
func setWindowMaxSize(window pointer, maxWidth, maxHeight int) {
	C.window_set_max_size((*C.GtkWindow)(window), C.int(maxWidth), C.int(maxHeight))
}
