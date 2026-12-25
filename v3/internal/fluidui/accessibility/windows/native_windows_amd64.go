//go:build windows && amd64

package windows

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	win "golang.org/x/sys/windows"
)

var (
	user32             = win.NewLazySystemDLL("user32.dll")
	comctl32           = win.NewLazySystemDLL("comctl32.dll")
	uia                = win.NewLazySystemDLL("uiautomationcore.dll")
	oleaut32           = win.NewLazySystemDLL("oleaut32.dll")
	isWindow           = user32.NewProc("IsWindow")
	windowThread       = user32.NewProc("GetWindowThreadProcessId")
	clientToScreen     = user32.NewProc("ClientToScreen")
	getClientRect      = user32.NewProc("GetClientRect")
	getDPI             = user32.NewProc("GetDpiForWindow")
	getGUIThreadInfo   = user32.NewProc("GetGUIThreadInfo")
	setSubclass        = comctl32.NewProc("SetWindowSubclass")
	removeSubclass     = comctl32.NewProc("RemoveWindowSubclass")
	defSubclass        = comctl32.NewProc("DefSubclassProc")
	returnProvider     = uia.NewProc("UiaReturnRawElementProvider")
	hostProvider       = uia.NewProc("UiaHostProviderFromHwnd")
	disconnectProvider = uia.NewProc("UiaDisconnectProvider")
	clientsListening   = uia.NewProc("UiaClientsAreListening")
	raiseEvent         = uia.NewProc("UiaRaiseAutomationEvent")
	raiseProperty      = uia.NewProc("UiaRaiseAutomationPropertyChangedEvent")
	raiseStructure     = uia.NewProc("UiaRaiseStructureChangedEvent")
	allocString        = oleaut32.NewProc("SysAllocStringLen")
	freeString         = oleaut32.NewProc("SysFreeString")
	createArray        = oleaut32.NewProc("SafeArrayCreateVector")
	putArray           = oleaut32.NewProc("SafeArrayPutElement")
	destroyArray       = oleaut32.NewProc("SafeArrayDestroy")
	hosts              sync.Map // HWND -> *nativeAdapter; removed before HWND reuse.
	subclassCallback   uintptr
)

func init() { subclassCallback = win.NewCallback(windowSubclass) }

type point struct{ X, Y int32 }
type winRect struct{ Left, Top, Right, Bottom int32 }

type nativeAdapter struct {
	owner  *Adapter
	hwnd   uintptr
	thread uint32
	// All fields below are protected by owner.mu.
	elements map[fluidui.AccessibilityID]*element
	origin   point
	client   winRect
	scale    float64
}

func newNativeAdapter(a *Adapter, hwnd uintptr) (*nativeAdapter, error) {
	for _, p := range []*win.LazyProc{isWindow, windowThread, clientToScreen, getClientRect, getDPI, getGUIThreadInfo, setSubclass, removeSubclass, defSubclass, returnProvider, hostProvider, disconnectProvider, clientsListening, raiseEvent, raiseProperty, raiseStructure, allocString, freeString, createArray, putArray, destroyArray} {
		if err := p.Find(); err != nil {
			return nil, fmt.Errorf("load Windows accessibility API: %w", err)
		}
	}
	valid, _, _ := isWindow.Call(hwnd)
	if hwnd == 0 || valid == 0 {
		return nil, fmt.Errorf("accessibility host must be a live HWND")
	}
	var process uint32
	thread, _, _ := windowThread.Call(hwnd, uintptr(unsafe.Pointer(&process)))
	if process != win.GetCurrentProcessId() || uint32(thread) != win.GetCurrentThreadId() {
		return nil, ErrWindowThread
	}
	n := &nativeAdapter{owner: a, hwnd: hwnd, thread: uint32(thread), elements: make(map[fluidui.AccessibilityID]*element), scale: 1}
	if _, exists := hosts.LoadOrStore(hwnd, n); exists {
		return nil, fmt.Errorf("HWND already has an accessibility adapter")
	}
	n.elements[0] = newElement(n, 0)
	a.native = n
	if err := n.updateGeometry(); err != nil {
		hosts.Delete(hwnd)
		n.elements[0].release()
		return nil, err
	}
	ok, _, err := setSubclass.Call(hwnd, subclassCallback, n.elements[0].address(simpleInterface), 0)
	if ok == 0 {
		hosts.Delete(hwnd)
		n.elements[0].release()
		return nil, fmt.Errorf("install accessibility window subclass: %w", err)
	}
	return n, nil
}

func (n *nativeAdapter) updateGeometry() error {
	var origin point
	var client winRect
	ok, _, err := clientToScreen.Call(n.hwnd, uintptr(unsafe.Pointer(&origin)))
	if ok == 0 {
		return fmt.Errorf("accessibility client origin: %w", err)
	}
	ok, _, err = getClientRect.Call(n.hwnd, uintptr(unsafe.Pointer(&client)))
	if ok == 0 {
		return fmt.Errorf("accessibility client rectangle: %w", err)
	}
	dpi, _, _ := getDPI.Call(n.hwnd)
	if dpi == 0 {
		return fmt.Errorf("accessibility host has no DPI")
	}
	n.origin, n.client, n.scale = origin, client, float64(dpi)/96
	return nil
}

func (n *nativeAdapter) publish(next *snapshot) error {
	// Always publish the snapshot for synchronous queries. Only subscribed
	// clients need property diffs and events. Call UIA outside the lock.
	listening, _, _ := clientsListening.Call()
	a := n.owner
	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return ErrClosed
	}
	oldOrigin, oldClient, oldScale := n.origin, n.client, n.scale
	if err := n.updateGeometry(); err != nil {
		a.mu.Unlock()
		return err
	}
	before := a.snapshot
	var removed []*element
	for id, e := range n.elements {
		if id == 0 {
			continue
		}
		if _, ok := next.index[id]; !ok {
			e.active = false
			delete(n.elements, id)
			removed = append(removed, e)
		}
	}
	for id := range next.index {
		if n.elements[id] == nil {
			n.elements[id] = newElement(n, id)
		}
	}
	n.rebaseTextRanges(before, next)
	a.replaceSnapshot(next)
	var events []notification
	if listening != 0 {
		events = n.changes(before, next)
	}
	// Changes now own their values. Keep only the old tree structure and
	// map storage, releasing references to any text, geometry and controls.
	if cap(before.order) <= max(64, 2*len(next.order)) {
		for i := range before.order {
			node := &before.order[i]
			*node = fluidui.AccessibilityNode{ID: node.ID, Parent: node.Parent}
		}
		a.spare = before
	}
	if listening != 0 && (n.origin != oldOrigin || n.client != oldClient || n.scale != oldScale) {
		n.elements[0].addRef()
		events = append(events, notification{element: n.elements[0], event: 20008})
	}
	a.mu.Unlock()
	// UIA may reenter the provider while raising events or disconnecting it.
	// Never hold the snapshot mutex across these calls.
	for _, e := range removed {
		e.disconnect()
	}
	for _, event := range events {
		event.raise()
	}
	return nil
}

func (n *nativeAdapter) close() error { return n.detach(false) }

func (n *nativeAdapter) detach(destroying bool) error {
	a := n.owner
	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return nil
	}
	if win.GetCurrentThreadId() != n.thread {
		a.mu.Unlock()
		return ErrWindowThread
	}
	root := n.elements[0]
	a.mu.Unlock()
	ok, _, err := removeSubclass.Call(n.hwnd, subclassCallback, root.address(simpleInterface))
	if ok == 0 && !destroying {
		return fmt.Errorf("remove accessibility window subclass: %w", err)
	}
	a.mu.Lock()
	a.closed = true
	a.pending = nil
	a.snapshot = emptySnapshot()
	a.spare = nil
	elements := n.elements
	n.elements = nil
	for _, e := range elements {
		e.active = false
	}
	a.mu.Unlock()
	hosts.Delete(n.hwnd)
	returnProvider.Call(n.hwnd, 0, 0, 0)
	for _, e := range elements {
		e.disconnect()
	}
	return nil
}

func windowSubclass(hwnd, message, wparam, lparam, id, data uintptr) uintptr {
	if entry, ok := hosts.Load(hwnd); ok {
		n := entry.(*nativeAdapter)
		switch message {
		case 0x003d: // WM_GETOBJECT / UiaRootObjectId
			if int32(lparam) == -25 {
				n.owner.mu.Lock()
				root := n.elements[0]
				if root != nil {
					root.addRef()
				}
				n.owner.mu.Unlock()
				if root != nil {
					result, _, _ := returnProvider.Call(hwnd, wparam, lparam, root.address(simpleInterface))
					root.release()
					return result
				}
			}
		case 0x0082: // WM_NCDESTROY: remove our hook before the HWND can be reused.
			_ = n.detach(true)
		case 0x0007: // WM_SETFOCUS: the semantic focus may not have changed.
			n.owner.mu.Lock()
			var focused *element
			if focus, ok := n.owner.snapshot.focused(); ok {
				focused = n.elements[focus]
				focused.addRef()
			}
			n.owner.mu.Unlock()
			if focused != nil {
				raiseEvent.Call(focused.address(simpleInterface), 20005)
				focused.release()
			}
		}
	}
	result, _, _ := defSubclass.Call(hwnd, message, wparam, lparam)
	return result
}

func (n *nativeAdapter) hasFocus() bool {
	// GetFocus would query the arbitrary COM callback thread's input queue.
	var info struct {
		Size, Flags                                        uint32
		Active, Focus, Capture, MenuOwner, MoveSize, Caret uintptr
		CaretRect                                          winRect
	}
	info.Size = uint32(unsafe.Sizeof(info))
	ok, _, _ := getGUIThreadInfo.Call(uintptr(n.thread), uintptr(unsafe.Pointer(&info)))
	return ok != 0 && info.Focus == n.hwnd
}

func (n *nativeAdapter) refreshGeometry() error {
	a := n.owner
	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return ErrClosed
	}
	origin, client, scale := n.origin, n.client, n.scale
	if err := n.updateGeometry(); err != nil {
		a.mu.Unlock()
		return err
	}
	changed := origin != n.origin || client != n.client || scale != n.scale
	var event notification
	if changed {
		event = notification{element: n.elements[0], event: 20008}
		event.element.addRef()
	}
	a.mu.Unlock()
	if changed {
		event.raise()
	}
	return nil
}
