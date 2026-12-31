//go:build windows && amd64

package windows

import (
	"math"
	"runtime"
	"sync"
	"unicode/utf16"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	win "golang.org/x/sys/windows"
)

// Native ABI declarations follow the Windows SDK UIAutomationCore.h. These
// are independent IUnknown interfaces, not a C++ inheritance hierarchy.
const (
	sOK             = uintptr(0)
	eNoInterface    = uintptr(0x80004002)
	ePointer        = uintptr(0x80004003)
	eFail           = uintptr(0x80004005)
	eInvalidArg     = uintptr(0x80070057)
	eOutOfMemory    = uintptr(0x8007000e)
	eAccessDenied   = uintptr(0x80070005)
	uiaUnavailable  = uintptr(0x80040201)
	uiaNotEnabled   = uintptr(0x80040200)
	uiaNotSupported = uintptr(0x80040204)
)

const (
	simpleInterface = iota
	fragmentInterface
	rootInterface
	invokeInterface
	toggleInterface
	expandInterface
	rangeInterface
	valueInterface
	textInterface
	selectionInterface
	selectionItemInterface
	gridInterface
	gridItemInterface
	scrollInterface
	scrollItemInterface
	interfaceCount
)

var (
	iidUnknown  = win.GUID{Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidSimple   = win.GUID{Data1: 0xd6dd68d1, Data2: 0x86fd, Data3: 0x4332, Data4: [8]byte{0x86, 0x66, 0x9a, 0xbe, 0xde, 0xa2, 0xd2, 0x4c}}
	iidFragment = win.GUID{Data1: 0xf7063da8, Data2: 0x8359, Data3: 0x439c, Data4: [8]byte{0x92, 0x97, 0xbb, 0xc5, 0x29, 0x9a, 0x7d, 0x87}}
	iidRoot     = win.GUID{Data1: 0x620ce2a5, Data2: 0xab8f, Data3: 0x40a9, Data4: [8]byte{0x86, 0xcb, 0xde, 0x3c, 0x75, 0x59, 0x9b, 0x58}}
	iidInvoke   = win.GUID{Data1: 0x54fcb24b, Data2: 0xe18e, Data3: 0x47a2, Data4: [8]byte{0xb4, 0xd3, 0xec, 0xcb, 0xe7, 0x75, 0x99, 0xa2}}
	iidToggle   = win.GUID{Data1: 0x56d00bd0, Data2: 0xc4f4, Data3: 0x433c, Data4: [8]byte{0xa8, 0x36, 0x1a, 0x52, 0xa5, 0x7e, 0x08, 0x92}}
	iidExpand   = win.GUID{Data1: 0xd847d3a5, Data2: 0xcab0, Data3: 0x4a98, Data4: [8]byte{0x8c, 0x32, 0xec, 0xb4, 0x5c, 0x59, 0xad, 0x24}}
	iidRange    = win.GUID{Data1: 0x36dc7aef, Data2: 0x33e6, Data3: 0x4691, Data4: [8]byte{0xaf, 0xe1, 0x2b, 0xe7, 0x27, 0x4b, 0x3d, 0x33}}
	vtables     [interfaceCount][]uintptr
	vtableOnce  sync.Once
	vtablePin   runtime.Pinner
	registry    = struct {
		sync.Mutex
		values map[uintptr]*element
	}{values: make(map[uintptr]*element)}
	pointCallback uintptr
)

type element struct {
	interfaces [interfaceCount]uintptr
	pin        runtime.Pinner
	native     *nativeAdapter
	id         fluidui.AccessibilityID
	active     bool   // owner.mu
	refs       uint32 // registry.Mutex; one initial adapter-owned reference
}

func newElement(n *nativeAdapter, id fluidui.AccessibilityID) *element {
	vtableOnce.Do(initVtables)
	return &element{native: n, id: id, active: true, refs: 1}
}

// Most rows in a virtual list leave the viewport before a client asks for
// them. Pin the COM interfaces and register their addresses only when an
// address actually escapes to UI Automation.
func (e *element) address(i int) uintptr {
	registry.Lock()
	defer registry.Unlock()
	if e.interfaces[0] == 0 {
		e.pin.Pin(e)
		for j := range e.interfaces {
			e.interfaces[j] = uintptr(unsafe.Pointer(&vtables[j][0]))
			registry.values[e.rawAddress(j)] = e
		}
	}
	return e.rawAddress(i)
}

// rawAddress requires registry.Mutex and a pinned element.
func (e *element) rawAddress(i int) uintptr { return uintptr(unsafe.Pointer(&e.interfaces[i])) }

// A queued notification can own a reference before it calls address.
// Keep the normal disconnect path for these and all exposed providers.
func (e *element) disconnect() {
	registry.Lock()
	exposed := e.interfaces[0] != 0 || e.refs > 1
	registry.Unlock()
	if exposed {
		disconnectProvider.Call(e.address(simpleInterface))
	}
	e.release()
}

func lookup(address uintptr) *element {
	registry.Lock()
	e := registry.values[address]
	registry.Unlock()
	return e
}

func (e *element) addRef() uint32 {
	registry.Lock()
	e.refs++
	refs := e.refs
	registry.Unlock()
	return refs
}

func (e *element) release() uint32 {
	registry.Lock()
	e.refs--
	refs := e.refs
	if refs == 0 && e.interfaces[0] != 0 {
		for i := range e.interfaces {
			delete(registry.values, e.rawAddress(i))
		}
		e.pin.Unpin()
	}
	registry.Unlock()
	return refs
}

func initVtables() {
	unknown := []uintptr{win.NewCallback(comQuery), win.NewCallback(comAddRef), win.NewCallback(comRelease)}
	makeTable := func(index int, methods ...uintptr) {
		vtables[index] = append(append([]uintptr(nil), unknown...), methods...)
		vtablePin.Pin(&vtables[index][0])
	}
	makeTable(simpleInterface, win.NewCallback(comOptions), win.NewCallback(comPattern), win.NewCallback(comProperty), win.NewCallback(comHost))
	makeTable(fragmentInterface, win.NewCallback(comNavigate), win.NewCallback(comRuntimeID), win.NewCallback(comBounds), win.NewCallback(comEmbedded), win.NewCallback(comSetFocus), win.NewCallback(comRoot))
	pointCallback = win.NewCallback(comPoint)
	makeTable(rootInterface, pointThunkAddress(), win.NewCallback(comGetFocus))
	makeTable(invokeInterface, win.NewCallback(comInvoke))
	makeTable(toggleInterface, win.NewCallback(comToggle), win.NewCallback(comToggleState))
	makeTable(expandInterface, win.NewCallback(comExpand), win.NewCallback(comCollapse), win.NewCallback(comExpandedState))
	rangeSetCallback = win.NewCallback(comRangeSet)
	makeTable(selectionInterface, win.NewCallback(comSelection), win.NewCallback(comMultiple), win.NewCallback(comSelectionRequired))
	makeTable(selectionItemInterface, win.NewCallback(comSelectItem), win.NewCallback(comSelectItem), win.NewCallback(comRemoveItem), win.NewCallback(comSelected), win.NewCallback(comSelectionContainer))
	makeTable(gridInterface, win.NewCallback(comGridItem), win.NewCallback(comRows), win.NewCallback(comColumns))
	makeTable(gridItemInterface, win.NewCallback(comRow), win.NewCallback(comColumn), win.NewCallback(comSpan), win.NewCallback(comSpan), win.NewCallback(comGridContainer))
	scrollSetCallback = win.NewCallback(comScrollSet)
	makeTable(scrollInterface, win.NewCallback(comScroll), scrollSetThunkAddress(), win.NewCallback(comScrollX), win.NewCallback(comScrollY), win.NewCallback(comScrollWidth), win.NewCallback(comScrollHeight), win.NewCallback(comScrollHorizontal), win.NewCallback(comScrollVertical))
	makeTable(scrollItemInterface, win.NewCallback(comScrollItem))
	makeTable(valueInterface, win.NewCallback(comValueSet), win.NewCallback(comValueGet), win.NewCallback(comValueReadOnly))
	makeTable(textInterface, win.NewCallback(comTextSelection), win.NewCallback(comTextVisible), win.NewCallback(comTextFromChild), win.NewCallback(comTextFromPoint), win.NewCallback(comTextDocument), win.NewCallback(comTextSupportedSelection))
	makeTable(rangeInterface, rangeSetThunkAddress(), win.NewCallback(comRangeValue), win.NewCallback(comRangeReadOnly), win.NewCallback(comRangeMaximum), win.NewCallback(comRangeMinimum), win.NewCallback(comRangeChange), win.NewCallback(comRangeChange))
}

func comQuery(this, iid, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	if iid == 0 {
		return ePointer
	}
	e := lookup(this)
	if e == nil {
		return uiaUnavailable
	}
	index := -1
	switch *(*win.GUID)(unsafe.Pointer(iid)) {
	case iidUnknown, iidSimple:
		index = simpleInterface
	case iidFragment:
		index = fragmentInterface
	case iidRoot:
		if e.id == 0 {
			index = rootInterface
		}
	case iidInvoke:
		index = invokeInterface
	case iidToggle:
		index = toggleInterface
	case iidExpand:
		index = expandInterface
	case iidSelection:
		index = selectionInterface
	case iidSelectionItem:
		index = selectionItemInterface
	case iidGrid:
		index = gridInterface
	case iidGridItem:
		index = gridItemInterface
	case iidValue:
		index = valueInterface
	case iidText:
		index = textInterface
	case iidScroll:
		index = scrollInterface
	case iidScrollItem:
		index = scrollItemInterface
	case iidRange:
		index = rangeInterface
	}
	if index < 0 {
		return eNoInterface
	}
	e.addRef()
	*(*uintptr)(unsafe.Pointer(out)) = e.address(index)
	return sOK
}

func comAddRef(this uintptr) uintptr {
	if e := lookup(this); e != nil {
		return uintptr(e.addRef())
	}
	return 0
}
func comRelease(this uintptr) uintptr {
	if e := lookup(this); e != nil {
		return uintptr(e.release())
	}
	return 0
}

func withElement(this uintptr, f func(*element, fluidui.AccessibilityNode) uintptr) uintptr {
	e := lookup(this)
	if e == nil {
		return uiaUnavailable
	}
	a := e.native.owner
	a.mu.Lock()
	before := len(a.pending)
	defer func() {
		queued := len(a.pending) > before
		a.mu.Unlock()
		if queued {
			a.wakePending()
		}
	}()
	if a.closed || !e.active {
		return uiaUnavailable
	}
	return f(e, a.snapshot.node(e.id))
}

func comOptions(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	return withElement(this, func(_ *element, _ fluidui.AccessibilityNode) uintptr {
		// ServerSideProvider. UIA may call from any thread; the snapshot lock
		// provides synchronisation. Do not claim a COM apartment model.
		*(*int32)(unsafe.Pointer(out)) = 2
		return sOK
	})
}

func patternIndex(n fluidui.AccessibilityNode, pattern uint32) int {
	switch pattern {
	case 10004:
		if n.Scroll != nil {
			return scrollInterface
		}
	case 10017:
		if n.Actions&fluidui.AccessibilityScrollIntoView != 0 {
			return scrollItemInterface
		}
	case 10000: // Invoke
		if n.Actions&fluidui.AccessibilityActivate != 0 && n.Pressed == "" && n.Checked == "" && n.Expanded == "" {
			return invokeInterface
		}
	case 10015: // Toggle
		if n.Pressed != "" || n.Role != fluidui.AccessibilityRadio && n.Checked != "" {
			return toggleInterface
		}
	case 10005: // ExpandCollapse
		if n.Expanded != "" {
			return expandInterface
		}
	case 10001:
		if selectionContainer(n.Role) {
			return selectionInterface
		}
	case 10010:
		if n.Selected != "" {
			return selectionItemInterface
		}
	case 10006:
		if n.Role == fluidui.AccessibilityGrid || n.Role == fluidui.AccessibilityTable {
			return gridInterface
		}
	case 10007:
		if n.Role == fluidui.AccessibilityCell {
			return gridItemInterface
		}
	case 10002: // Value
		if n.Text != nil && !n.Text.Multiline {
			return valueInterface
		}
	case 10014: // Text
		if n.Text != nil && !n.Text.Protected {
			return textInterface
		}
	case 10003: // RangeValue
		if n.Range != nil {
			return rangeInterface
		}
	}
	return -1
}

func comPattern(this, pattern, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if index := patternIndex(n, uint32(pattern)); index >= 0 {
			e.addRef()
			*(*uintptr)(unsafe.Pointer(out)) = e.address(index)
		}
		return sOK
	})
}

type variant struct {
	kind     uint16
	reserved [3]uint16
	data     [2]uintptr
}

func boolVariant(value bool) variant {
	v := variant{kind: 11} // VT_BOOL / VARIANT_TRUE is -1, not Win32 TRUE.
	if value {
		v.data[0] = 0xffff
	}
	return v
}

func intVariant(value int32) variant {
	return variant{kind: 3, data: [2]uintptr{uintptr(uint32(value))}}
}
func doubleVariant(value float64) variant {
	return variant{kind: 5, data: [2]uintptr{uintptr(math.Float64bits(value))}}
}

func stringVariant(value string) (variant, uintptr) {
	units := utf16.Encode([]rune(value))
	var data uintptr
	if len(units) > 0 {
		data = uintptr(unsafe.Pointer(&units[0]))
	}
	bstr, _, _ := allocString.Call(data, uintptr(len(units)))
	runtime.KeepAlive(units)
	if bstr == 0 {
		return variant{}, eOutOfMemory
	}
	return variant{kind: 8, data: [2]uintptr{bstr}}, sOK
}

func property(n fluidui.AccessibilityNode, id uint32) (variant, uintptr) {
	switch id {
	case 30003:
		return intVariant(controlType(n.Role)), sOK
	case 30005:
		return stringVariant(n.Name)
	case 30008:
		return boolVariant(n.Focused), sOK
	case 30009:
		return boolVariant(!n.Disabled && n.Actions&fluidui.AccessibilityFocus != 0), sOK
	case 30010:
		return boolVariant(!n.Disabled), sOK
	case 30011:
		return stringVariant(n.WidgetID)
	case 30013:
		return stringVariant(n.Description)
	case 30016, 30017:
		return boolVariant(true), sOK
	case 30019:
		return boolVariant(n.Text != nil && n.Text.Protected), sOK
	case 30022:
		return boolVariant(n.Offscreen), sOK
	case 30024:
		return stringVariant("FluidUI")
	case 30026:
		if n.Busy {
			return stringVariant("Busy")
		}
		return stringVariant(n.ValueText)
	case 30152:
		return intVariant(int32(n.PositionInSet)), sOK
	case 30153:
		return intVariant(int32(n.SetSize)), sOK
	case 30154:
		return intVariant(int32(n.Level)), sOK
	case 30173: // HeadingLevel
		return intVariant(headingLevel(n)), sOK
	case 30135: // LiveSetting
		return intVariant(liveSetting(n)), sOK
	case 30034:
		return boolVariant(patternIndex(n, 10004) >= 0), sOK
	case 30035:
		return boolVariant(patternIndex(n, 10017) >= 0), sOK
	case 30053, 30054, 30055, 30056, 30057, 30058:
		if s := n.Scroll; s != nil {
			switch id {
			case 30053:
				return doubleVariant(scrollPercent(s.X, s.MaxX)), sOK
			case 30054:
				return doubleVariant(scrollView(s.ViewWidth, s.MaxX)), sOK
			case 30055:
				return doubleVariant(scrollPercent(s.Y, s.MaxY)), sOK
			case 30056:
				return doubleVariant(scrollView(s.ViewHeight, s.MaxY)), sOK
			case 30057:
				return boolVariant(s.MaxX > 0), sOK
			case 30058:
				return boolVariant(s.MaxY > 0), sOK
			}
		}
	case 30036:
		return boolVariant(patternIndex(n, 10010) >= 0), sOK
	case 30037:
		return boolVariant(patternIndex(n, 10001) >= 0), sOK
	case 30079:
		return boolVariant(n.Selected == fluidui.AccessibilityTrue), sOK
	case 30040:
		return boolVariant(patternIndex(n, 10014) >= 0), sOK
	case 30043:
		return boolVariant(patternIndex(n, 10002) >= 0), sOK
	case 30045:
		if n.Text != nil {
			return stringVariant(n.Text.Value)
		}
	case 30046:
		return boolVariant(n.Text == nil || n.Text.ReadOnly), sOK
	case 30028:
		return boolVariant(patternIndex(n, 10005) >= 0), sOK
	case 30031:
		return boolVariant(patternIndex(n, 10000) >= 0), sOK
	case 30033:
		return boolVariant(patternIndex(n, 10003) >= 0), sOK
	case 30041:
		return boolVariant(patternIndex(n, 10015) >= 0), sOK
	case 30047:
		if n.Range != nil {
			return doubleVariant(n.Range.Value), sOK
		}
	case 30048:
		if n.Range != nil {
			return boolVariant(n.Actions&fluidui.AccessibilitySetValue == 0), sOK
		}
	case 30049:
		if n.Range != nil {
			return doubleVariant(n.Range.Min), sOK
		}
	case 30050:
		if n.Range != nil {
			return doubleVariant(n.Range.Max), sOK
		}
	case 30051, 30052:
		if n.Range != nil {
			return doubleVariant(math.NaN()), sOK
		}
	case 30070:
		if n.Expanded != "" {
			return intVariant(booleanState(n.Expanded)), sOK
		}
	case 30086:
		if patternIndex(n, 10015) >= 0 {
			return intVariant(toggleState(n)), sOK
		}
	case 30103:
		return boolVariant(!n.Invalid), sOK
	}
	// VT_EMPTY lets the host provider supply properties we do not implement.
	return variant{}, sOK
}

func comProperty(this, id, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*variant)(unsafe.Pointer(out)) = variant{}
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if e.id == 0 {
			switch uint32(id) {
			case 30003:
				*(*variant)(unsafe.Pointer(out)) = intVariant(50033) // Pane
			case 30016, 30017:
				*(*variant)(unsafe.Pointer(out)) = boolVariant(true)
			}
			return sOK
		}
		if uint32(id) == 30008 {
			n.Focused = n.Focused && e.native.hasFocus()
		}
		v, hr := property(n, uint32(id))
		*(*variant)(unsafe.Pointer(out)) = v
		return hr
	})
}

func comHost(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	var hwnd uintptr
	hr := withElement(this, func(e *element, _ fluidui.AccessibilityNode) uintptr {
		if e.id == 0 {
			hwnd = e.native.hwnd
		}
		return sOK
	})
	if hr != sOK || hwnd == 0 {
		return hr
	}
	hr, _, _ = hostProvider.Call(hwnd, out)
	return hr
}

func returnElement(e *element, index int, out uintptr) {
	if e != nil {
		e.addRef()
		*(*uintptr)(unsafe.Pointer(out)) = e.address(index)
	}
}

func comNavigate(this, direction, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	if direction > 4 {
		return eInvalidArg
	}
	return withElement(this, func(e *element, _ fluidui.AccessibilityNode) uintptr {
		if id, ok := e.native.owner.snapshot.navigate(e.id, uint32(direction)); ok {
			returnElement(e.native.elements[id], fragmentInterface, out)
		}
		return sOK
	})
}

func comRuntimeID(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	return withElement(this, func(e *element, _ fluidui.AccessibilityNode) uintptr {
		if e.id == 0 {
			return sOK
		}
		// Preserve all 64 bits; truncating IDs permits collisions after rollover.
		ids := [3]int32{3, int32(uint64(e.id) >> 32), int32(e.id)}
		array, _, _ := createArray.Call(3, 0, 3) // VT_I4, UiaAppendRuntimeId.
		if array == 0 {
			return eOutOfMemory
		}
		for i := int32(0); i < 3; i++ {
			hr, _, _ := putArray.Call(array, uintptr(unsafe.Pointer(&i)), uintptr(unsafe.Pointer(&ids[i])))
			if int32(hr) < 0 {
				destroyArray.Call(array)
				return hr
			}
		}
		*(*uintptr)(unsafe.Pointer(out)) = array
		return sOK
	})
}

func comBounds(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*fluidui.Rect)(unsafe.Pointer(out)) = fluidui.Rect{}
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		b := n.VisibleBounds
		if n.Offscreen {
			b = fluidui.Rect{}
		}
		if e.id == 0 {
			b = fluidui.Rect{W: float64(e.native.client.Right-e.native.client.Left) / e.native.scale, H: float64(e.native.client.Bottom-e.native.client.Top) / e.native.scale}
		}
		if b.W > 0 && b.H > 0 {
			b = fluidui.Rect{X: float64(e.native.origin.X) + b.X*e.native.scale, Y: float64(e.native.origin.Y) + b.Y*e.native.scale, W: b.W * e.native.scale, H: b.H * e.native.scale}
		}
		*(*fluidui.Rect)(unsafe.Pointer(out)) = b
		return sOK
	})
}

func comEmbedded(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	return withElement(this, func(_ *element, _ fluidui.AccessibilityNode) uintptr { return sOK })
}

func comRoot(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	return withElement(this, func(e *element, _ fluidui.AccessibilityNode) uintptr {
		returnElement(e.native.elements[0], rootInterface, out)
		return sOK
	})
}

// The amd64 thunk moves floating-point argument bits into integer argument
// registers before entering Go's syscall callback, which cannot accept floats.
func pointThunkAddress() uintptr

func comPoint(this, xBits, yBits, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	return withElement(this, func(e *element, _ fluidui.AccessibilityNode) uintptr {
		n := e.native
		x := (math.Float64frombits(uint64(xBits)) - float64(n.origin.X)) / n.scale
		y := (math.Float64frombits(uint64(yBits)) - float64(n.origin.Y)) / n.scale
		if !finite(x, y) {
			return eInvalidArg
		}
		if id, ok := n.owner.snapshot.hit(x, y); ok {
			returnElement(n.elements[id], fragmentInterface, out)
		} else if x >= 0 && y >= 0 && x < float64(n.client.Right-n.client.Left)/n.scale && y < float64(n.client.Bottom-n.client.Top)/n.scale {
			returnElement(n.elements[0], fragmentInterface, out)
		}
		return sOK
	})
}

func comGetFocus(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	return withElement(this, func(e *element, _ fluidui.AccessibilityNode) uintptr {
		if e.native.hasFocus() {
			if id, ok := e.native.owner.snapshot.focused(); ok {
				returnElement(e.native.elements[id], fragmentInterface, out)
			}
		}
		return sOK
	})
}

func queueAction(e *element, n fluidui.AccessibilityNode, action fluidui.AccessibilityAction, expanded fluidui.AccessibilityBoolean) uintptr {
	if n.Disabled {
		return uiaNotEnabled
	}
	if n.Actions&action == 0 {
		return uiaNotSupported
	}
	if !e.native.owner.enqueue(request{id: e.id, action: action, expanded: expanded}) {
		return eFail
	}
	return sOK
}

func comSetFocus(this uintptr) uintptr {
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		return queueAction(e, n, fluidui.AccessibilityFocus, "")
	})
}
func comInvoke(this uintptr) uintptr {
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if patternIndex(n, 10000) < 0 {
			return uiaNotSupported
		}
		return queueAction(e, n, fluidui.AccessibilityActivate, "")
	})
}
func comToggle(this uintptr) uintptr {
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if patternIndex(n, 10015) < 0 {
			return uiaNotSupported
		}
		return queueAction(e, n, fluidui.AccessibilityActivate, "")
	})
}
func comExpand(this uintptr) uintptr   { return setExpanded(this, fluidui.AccessibilityTrue) }
func comCollapse(this uintptr) uintptr { return setExpanded(this, fluidui.AccessibilityFalse) }
func setExpanded(this uintptr, expanded fluidui.AccessibilityBoolean) uintptr {
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if n.Expanded == "" {
			return uiaNotSupported
		}
		if n.Disabled {
			return uiaNotEnabled
		}
		return queueAction(e, n, fluidui.AccessibilityActivate, expanded)
	})
}

func comToggleState(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	return withElement(this, func(_ *element, n fluidui.AccessibilityNode) uintptr {
		if patternIndex(n, 10015) < 0 {
			return uiaNotSupported
		}
		*(*int32)(unsafe.Pointer(out)) = toggleState(n)
		return sOK
	})
}
func comExpandedState(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	return withElement(this, func(_ *element, n fluidui.AccessibilityNode) uintptr {
		if n.Expanded == "" {
			return uiaNotSupported
		}
		*(*int32)(unsafe.Pointer(out)) = booleanState(n.Expanded)
		return sOK
	})
}

// SetValue's unused double is in XMM1. The callback intentionally accepts only
// this; no floating-point decoding is necessary for a read-only provider.
func comRangeSet(this, bits uintptr) uintptr {
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if n.Disabled {
			return uiaNotEnabled
		}
		if n.Actions&fluidui.AccessibilitySetValue == 0 {
			return eAccessDenied
		}
		value := math.Float64frombits(uint64(bits))
		if n.Range == nil || math.IsNaN(value) || math.IsInf(value, 0) || value < n.Range.Min || value > n.Range.Max {
			return eInvalidArg
		}
		return queueCommand(e, fluidui.AccessibilityRequest{Action: fluidui.AccessibilitySetValue, Value: value})
	})
}
func comRangeReadOnly(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	return withElement(this, func(_ *element, n fluidui.AccessibilityNode) uintptr {
		*(*int32)(unsafe.Pointer(out)) = 0
		if n.Actions&fluidui.AccessibilitySetValue == 0 {
			*(*int32)(unsafe.Pointer(out)) = 1
		}
		return sOK
	})
}

func rangeNumber(this, out uintptr, field int) uintptr {
	if out == 0 {
		return ePointer
	}
	return withElement(this, func(_ *element, n fluidui.AccessibilityNode) uintptr {
		if n.Range == nil {
			return uiaNotSupported
		}
		value := math.NaN() // Step/large-step are absent from the semantic API.
		switch field {
		case 0:
			value = n.Range.Value
		case 1:
			value = n.Range.Max
		case 2:
			value = n.Range.Min
		}
		*(*float64)(unsafe.Pointer(out)) = value
		return sOK
	})
}
func comRangeValue(this, out uintptr) uintptr   { return rangeNumber(this, out, 0) }
func comRangeMaximum(this, out uintptr) uintptr { return rangeNumber(this, out, 1) }
func comRangeMinimum(this, out uintptr) uintptr { return rangeNumber(this, out, 2) }
func comRangeChange(this, out uintptr) uintptr  { return rangeNumber(this, out, 3) }
