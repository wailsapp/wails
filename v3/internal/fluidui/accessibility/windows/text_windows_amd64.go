//go:build windows && amd64

package windows

import (
	"math"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf16"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/segmenter"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	win "golang.org/x/sys/windows"
)

var (
	iidValue         = win.GUID{Data1: 0xc7935180, Data2: 0x6fb3, Data3: 0x4201, Data4: [8]byte{0xb1, 0x74, 0x7d, 0xf7, 0x3a, 0xdb, 0xf6, 0x4a}}
	iidText          = win.GUID{Data1: 0x3589c92c, Data2: 0x63f3, Data3: 0x4367, Data4: [8]byte{0x99, 0xbb, 0xad, 0xa6, 0x53, 0xb7, 0x7c, 0xf2}}
	iidTextRange     = win.GUID{Data1: 0x5347ad7b, Data2: 0xc355, Data3: 0x46f8, Data4: [8]byte{0xaf, 0xf5, 0x90, 0x90, 0x33, 0x58, 0x2f, 0x63}}
	rangeSetCallback uintptr
	rangeTable       []uintptr
	rangeOnce        sync.Once
	rangePin         runtime.Pinner
	ranges           = struct {
		sync.Mutex
		values map[uintptr]*textRange
	}{values: make(map[uintptr]*textRange)}
)

func rangeSetThunkAddress() uintptr

func queueCommand(e *element, r fluidui.AccessibilityRequest) uintptr {
	r.ID = e.id
	if e.native.owner.enqueue(request{id: e.id, action: r.Action, command: &r}) {
		return sOK
	}
	return eAccessDenied
}
func comValueSet(this, value uintptr) uintptr {
	if value == 0 {
		return eInvalidArg
	}
	text := win.UTF16PtrToString((*uint16)(unsafe.Pointer(value)))
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if n.Disabled {
			return uiaNotEnabled
		}
		if n.Text == nil || n.Text.ReadOnly {
			return eAccessDenied
		}
		return queueCommand(e, fluidui.AccessibilityRequest{Action: fluidui.AccessibilitySetText, Text: text})
	})
}
func writeString(out uintptr, text string) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	v, hr := stringVariant(text)
	if hr == sOK {
		*(*uintptr)(unsafe.Pointer(out)) = v.data[0]
	}
	return hr
}
func comValueGet(this, out uintptr) uintptr {
	return withElement(this, func(_ *element, n fluidui.AccessibilityNode) uintptr {
		if n.Text == nil {
			return uiaNotSupported
		}
		if n.Text.Protected {
			return eAccessDenied
		}
		return writeString(out, n.Text.Value)
	})
}
func comValueReadOnly(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	return withElement(this, func(_ *element, n fluidui.AccessibilityNode) uintptr {
		*(*int32)(unsafe.Pointer(out)) = 0
		if n.Text == nil || n.Text.ReadOnly {
			*(*int32)(unsafe.Pointer(out)) = 1
		}
		return sOK
	})
}

// Each range owns a COM reference to its original element. Hidden and recreated
// elements therefore cannot revive ranges retained by a screen reader.
// Offsets are clamped to the latest snapshot while holding the adapter lock.
type textRange struct {
	table      uintptr
	pin        runtime.Pinner
	owner      *element
	start, end int
	refs       uint32 // ranges lock
}

func initRangeTable() {
	rangeTable = []uintptr{
		win.NewCallback(rangeQuery), win.NewCallback(rangeAddRef), win.NewCallback(rangeRelease),
		win.NewCallback(rangeClone), win.NewCallback(rangeCompare), win.NewCallback(rangeCompareEndpoints),
		win.NewCallback(rangeExpand), win.NewCallback(rangeFindAttribute), win.NewCallback(rangeFindText),
		win.NewCallback(rangeAttribute), win.NewCallback(rangeRectangles), win.NewCallback(rangeElement),
		win.NewCallback(rangeText), win.NewCallback(rangeMove), win.NewCallback(rangeMoveEndpoint),
		win.NewCallback(rangeMoveByRange), win.NewCallback(rangeSelect), win.NewCallback(rangeSelect),
		win.NewCallback(rangeRemoveSelection), win.NewCallback(rangeScroll), win.NewCallback(rangeChildren),
	}
	rangePin.Pin(&rangeTable[0])
}
func newTextRange(e *element, start, end int) uintptr {
	rangeOnce.Do(initRangeTable)
	r := &textRange{table: uintptr(unsafe.Pointer(&rangeTable[0])), owner: e, start: start, end: end, refs: 1}
	r.pin.Pin(r)
	address := uintptr(unsafe.Pointer(r))
	e.addRef()
	ranges.Lock()
	ranges.values[address] = r
	ranges.Unlock()
	return address
}
func rangeLookup(address uintptr) *textRange {
	ranges.Lock()
	defer ranges.Unlock()
	return ranges.values[address]
}
func rangeAddRef(this uintptr) uintptr {
	ranges.Lock()
	defer ranges.Unlock()
	r := ranges.values[this]
	if r == nil {
		return 0
	}
	r.refs++
	return uintptr(r.refs)
}
func rangeRelease(this uintptr) uintptr {
	ranges.Lock()
	r := ranges.values[this]
	if r == nil {
		ranges.Unlock()
		return 0
	}
	r.refs--
	refs := r.refs
	if refs == 0 {
		delete(ranges.values, this)
	}
	ranges.Unlock()
	if refs == 0 {
		r.owner.release()
		r.pin.Unpin()
	}
	return uintptr(refs)
}
func rangeQuery(this, iid, out uintptr) uintptr {
	if out == 0 || iid == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	id := *(*win.GUID)(unsafe.Pointer(iid))
	if id != iidUnknown && id != iidTextRange {
		return eNoInterface
	}
	if rangeAddRef(this) == 0 {
		return uiaUnavailable
	}
	*(*uintptr)(unsafe.Pointer(out)) = this
	return sOK
}
func withRange(this uintptr, fn func(*textRange, fluidui.AccessibilityTextSnapshot) uintptr) uintptr {
	r := rangeLookup(this)
	if r == nil {
		return uiaUnavailable
	}
	return withElement(r.owner.address(simpleInterface), func(_ *element, n fluidui.AccessibilityNode) uintptr {
		if n.Text == nil || n.Text.Protected {
			return uiaNotSupported
		}
		length := n.Text.Length()
		r.start = min(max(r.start, 0), length)
		r.end = min(max(r.end, r.start), length)
		return fn(r, *n.Text)
	})
}
func putUnknownArray(out uintptr, values []uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	array, _, _ := createArray.Call(13, 0, uintptr(len(values))) // VT_UNKNOWN
	if array == 0 {
		return eOutOfMemory
	}
	for i, value := range values {
		index := int32(i)
		hr, _, _ := putArray.Call(array, uintptr(unsafe.Pointer(&index)), value)
		if uint32(hr) != 0 {
			destroyArray.Call(array)
			return hr
		}
	}
	*(*uintptr)(unsafe.Pointer(out)) = array
	return sOK
}
func textRanges(this, out uintptr, selection bool) uintptr {
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if n.Text == nil || n.Text.Protected {
			return uiaNotSupported
		}
		start, end := 0, n.Text.Length()
		if selection {
			start, end = min(n.Text.Anchor, n.Text.Caret), max(n.Text.Anchor, n.Text.Caret)
		}
		address := newTextRange(e, start, end)
		defer rangeRelease(address)
		return putUnknownArray(out, []uintptr{address})
	})
}
func comTextSelection(this, out uintptr) uintptr { return textRanges(this, out, true) }
func comTextVisible(this, out uintptr) uintptr {
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if n.Text == nil || n.Text.Protected {
			return uiaNotSupported
		}
		var result []uintptr
		start, end := -1, 0
		for _, b := range n.Text.Boxes {
			if overlap(b.Bounds, n.VisibleBounds) {
				if start < 0 {
					start = b.Start
				}
				end = b.End
			}
		}
		if start >= 0 {
			r := newTextRange(e, start, end)
			defer rangeRelease(r)
			result = append(result, r)
		}
		return putUnknownArray(out, result)
	})
}
func overlap(a, b fluidui.Rect) bool {
	return a.X+a.W > b.X && a.X < b.X+b.W && a.Y+a.H > b.Y && a.Y < b.Y+b.H
}
func comTextFromChild(this, child, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	return eInvalidArg
}
func comTextFromPoint(this, point, out uintptr) uintptr {
	if point == 0 || out == 0 {
		return ePointer
	}
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if n.Text == nil || n.Text.Protected {
			return uiaNotSupported
		}
		p := (*[2]float64)(unsafe.Pointer(point))
		best := math.Inf(1)
		offset := 0
		for _, box := range n.Text.Boxes {
			b := e.native.screenBounds(box.Bounds)
			dx := max(b[0]-p[0], 0, p[0]-b[0]-b[2])
			dy := max(b[1]-p[1], 0, p[1]-b[1]-b[3])
			if distance := dx*dx + dy*dy; distance < best {
				best = distance
				offset = box.Start
			}
		}
		*(*uintptr)(unsafe.Pointer(out)) = newTextRange(e, offset, offset)
		return sOK
	})
}
func comTextDocument(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if n.Text == nil || n.Text.Protected {
			return uiaNotSupported
		}
		*(*uintptr)(unsafe.Pointer(out)) = newTextRange(e, 0, n.Text.Length())
		return sOK
	})
}
func comTextSupportedSelection(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	return withElement(this, func(_ *element, n fluidui.AccessibilityNode) uintptr {
		*(*int32)(unsafe.Pointer(out)) = 0
		if n.Actions&fluidui.AccessibilitySetSelection != 0 {
			*(*int32)(unsafe.Pointer(out)) = 1
		}
		return sOK
	})
}
func rangeClone(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	return withRange(this, func(r *textRange, _ fluidui.AccessibilityTextSnapshot) uintptr {
		*(*uintptr)(unsafe.Pointer(out)) = newTextRange(r.owner, r.start, r.end)
		return sOK
	})
}
func rangeCompare(this, other, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*int32)(unsafe.Pointer(out)) = 0
	return withRange(this, func(r *textRange, t fluidui.AccessibilityTextSnapshot) uintptr {
		o := rangeLookup(other)
		if o == nil || o.owner != r.owner {
			return sOK
		}
		length := t.Length()
		if r.start == min(max(o.start, 0), length) && r.end == min(max(o.end, 0), length) {
			*(*int32)(unsafe.Pointer(out)) = 1
		}
		return sOK
	})
}
func endpoint(r *textRange, which uintptr) int {
	if which == 0 {
		return r.start
	}
	return r.end
}
func rangeCompareEndpoints(this, which, other, otherWhich, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	if which > 1 || otherWhich > 1 {
		return eInvalidArg
	}
	return withRange(this, func(r *textRange, t fluidui.AccessibilityTextSnapshot) uintptr {
		o := rangeLookup(other)
		if o == nil || o.owner != r.owner {
			return eInvalidArg
		}
		*(*int32)(unsafe.Pointer(out)) = int32(endpoint(r, which) - min(max(endpoint(o, otherWhich), 0), t.Length()))
		return sOK
	})
}
func unitBounds(t fluidui.AccessibilityTextSnapshot, offset, unit int) (int, int) {
	runes := []rune(t.Value)
	length := len(runes)
	offset = min(max(offset, 0), length)
	if unit >= 5 {
		return 0, length
	}
	if length == 0 {
		return 0, 0
	}
	if offset == length {
		offset--
	}
	start, end := offset, offset+1
	switch unit {
	case 0:
		var segment segmenter.Segmenter
		segment.Init(runes)
		for it := segment.GraphemeIterator(); it.Next(); {
			g := it.Grapheme()
			if offset >= g.Offset && offset < g.Offset+len(g.Text) {
				return g.Offset, g.Offset + len(g.Text)
			}
		}
		return start, end
	case 1:
		for run := range t.Styles() {
			if offset >= run.Start && offset < run.End {
				return max(0, run.Start), min(length, run.End)
			}
		}
		return 0, length
	case 2:
		for start > 0 && !unicode.IsSpace(runes[start-1]) {
			start--
		}
		for end < length && !unicode.IsSpace(runes[end]) {
			end++
		}
		for end < length && unicode.IsSpace(runes[end]) {
			end++
		}
	default:
		for start > 0 && runes[start-1] != '\n' {
			start--
		}
		for end < length && runes[end-1] != '\n' {
			end++
		}
		if unit == 3 {
			for _, b := range t.Boxes {
				if b.Start == offset {
					start, end = b.Start, b.End
					for _, v := range t.Boxes {
						if v.Bounds.Y == b.Bounds.Y {
							start = min(start, v.Start)
							end = max(end, v.End)
						}
					}
					break
				}
			}
		}
	}
	return start, end
}
func rangeExpand(this, unit uintptr) uintptr {
	if unit > 6 {
		return eInvalidArg
	}
	return withRange(this, func(r *textRange, t fluidui.AccessibilityTextSnapshot) uintptr {
		r.start, r.end = unitBounds(t, r.start, int(unit))
		return sOK
	})
}
func rangeFindText(this, text, backward, ignoreCase, out uintptr) uintptr {
	if out == 0 || text == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	needle := []rune(win.UTF16PtrToString((*uint16)(unsafe.Pointer(text))))
	if len(needle) == 0 {
		return eInvalidArg
	}
	return withRange(this, func(r *textRange, t fluidui.AccessibilityTextSnapshot) uintptr {
		hay := []rune(t.Value)
		found := -1
		for i := r.start; i+len(needle) <= r.end; i++ {
			a, b := string(hay[i:i+len(needle)]), string(needle)
			matches := a == b
			if ignoreCase != 0 {
				matches = strings.EqualFold(a, b)
			}
			if matches {
				found = i
				if backward == 0 {
					break
				}
			}
		}
		if found >= 0 {
			*(*uintptr)(unsafe.Pointer(out)) = newTextRange(r.owner, found, found+len(needle))
		}
		return sOK
	})
}
func reservedAttribute(out uintptr, name string) uintptr {
	var value uintptr
	hr, _, _ := uia.NewProc(name).Call(uintptr(unsafe.Pointer(&value)))
	if uint32(hr) == 0 {
		*(*variant)(unsafe.Pointer(out)) = variant{kind: 13, data: [2]uintptr{value}}
	}
	return hr
}
func rangeAttribute(this, attribute, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*variant)(unsafe.Pointer(out)) = variant{}
	return withRange(this, func(r *textRange, t fluidui.AccessibilityTextSnapshot) uintptr {
		if attribute == 40015 {
			*(*variant)(unsafe.Pointer(out)) = boolVariant(t.ReadOnly)
			return sOK
		}
		key, defaultValue, supported := attributeKey(attribute)
		if !supported {
			return reservedAttribute(out, "UiaGetReservedNotSupportedValue")
		}
		value := ""
		seen := false
		start, end := attributeQueryBounds(t, r.start, r.end)
		for run := range t.AttributeRanges(start, end, key, defaultValue) {
			if seen && value != run.Value {
				return reservedAttribute(out, "UiaGetReservedMixedAttributeValue")
			}
			value, seen = run.Value, true
		}
		if !seen {
			value = defaultValue
		}
		if value == "" {
			return reservedAttribute(out, "UiaGetReservedNotSupportedValue")
		}
		var v variant
		hr := sOK
		switch attribute {
		case 40005:
			v, hr = stringVariant(value)
		case 40006:
			size, err := strconv.ParseFloat(value, 64)
			if err != nil {
				return reservedAttribute(out, "UiaGetReservedNotSupportedValue")
			}
			v = doubleVariant(size)
		case 40007:
			weight, err := strconv.Atoi(value)
			if err != nil {
				return reservedAttribute(out, "UiaGetReservedNotSupportedValue")
			}
			v = intVariant(int32(weight))
		case 40008:
			parts := strings.Split(value, ",")
			if len(parts) != 3 {
				return reservedAttribute(out, "UiaGetReservedNotSupportedValue")
			}
			color := int32(0)
			for i, part := range parts {
				component, err := strconv.Atoi(part)
				if err != nil || component < 0 || component > 255 {
					return reservedAttribute(out, "UiaGetReservedNotSupportedValue")
				}
				color |= int32(component) << (8 * i)
			}
			v = intVariant(color)
		case 40014:
			v = boolVariant(value == "italic" || value == "oblique")
		case 40026:
			style := int32(0)
			if value == "true" {
				style = 1
			}
			v = intVariant(style)
		case 40030:
			style := int32(0)
			if value != "none" {
				style = 1
			}
			v = intVariant(style)
		}
		*(*variant)(unsafe.Pointer(out)) = v
		return hr
	})
}
func rangeRectangles(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	return withRange(this, func(r *textRange, t fluidui.AccessibilityTextSnapshot) uintptr {
		var boxes []fluidui.Rect
		for _, b := range t.Boxes {
			if b.End > r.start && b.Start < r.end && overlap(b.Bounds, r.owner.native.owner.snapshot.nodes[r.owner.id].VisibleBounds) {
				boxes = append(boxes, b.Bounds)
			}
		}
		array, _, _ := createArray.Call(5, 0, uintptr(len(boxes)*4))
		if array == 0 {
			return eOutOfMemory
		}
		for i, b := range boxes {
			rect := r.owner.native.screenBounds(b)
			for j, value := range rect {
				index := int32(i*4 + j)
				hr, _, _ := putArray.Call(array, uintptr(unsafe.Pointer(&index)), uintptr(unsafe.Pointer(&value)))
				if uint32(hr) != 0 {
					destroyArray.Call(array)
					return hr
				}
			}
		}
		*(*uintptr)(unsafe.Pointer(out)) = array
		return sOK
	})
}
func rangeElement(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	return withRange(this, func(r *textRange, _ fluidui.AccessibilityTextSnapshot) uintptr {
		r.owner.addRef()
		*(*uintptr)(unsafe.Pointer(out)) = r.owner.address(simpleInterface)
		return sOK
	})
}
func rangeText(this, maxLength, out uintptr) uintptr {
	return withRange(this, func(r *textRange, t fluidui.AccessibilityTextSnapshot) uintptr {
		limit := int32(maxLength)
		if limit < -1 {
			return eInvalidArg
		}
		text := []rune(t.Value)[r.start:r.end]
		if limit >= 0 {
			units := utf16.Encode(text)
			if len(units) > int(limit) {
				units = units[:limit]
				if len(units) > 0 && units[len(units)-1] >= 0xd800 && units[len(units)-1] <= 0xdbff {
					units = units[:len(units)-1]
				}
				text = utf16.Decode(units)
			}
		}
		return writeString(out, string(text))
	})
}
func moveOffset(t fluidui.AccessibilityTextSnapshot, offset, unit, count int) (int, int) {
	length := t.Length()
	moved := 0
	for count > 0 && offset < length {
		_, end := unitBounds(t, offset, unit)
		if end <= offset {
			break
		}
		offset = end
		count--
		moved++
	}
	for count < 0 && offset > 0 {
		start, _ := unitBounds(t, offset-1, unit)
		if start >= offset {
			break
		}
		offset = start
		count++
		moved--
	}
	return offset, moved
}
func rangeMove(this, unit, count, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	if unit > 6 {
		return eInvalidArg
	}
	return withRange(this, func(r *textRange, t fluidui.AccessibilityTextSnapshot) uintptr {
		nonempty := r.start != r.end
		position, moved := moveOffset(t, r.start, int(unit), int(int32(count)))
		if nonempty && position == t.Length() && position > 0 {
			position, _ = unitBounds(t, position-1, int(unit))
			if moved > 0 {
				moved--
			}
		}
		r.start, r.end = position, position
		if nonempty {
			r.start, r.end = unitBounds(t, position, int(unit))
		}
		*(*int32)(unsafe.Pointer(out)) = int32(moved)
		return sOK
	})
}
func rangeMoveEndpoint(this, which, unit, count, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	if which > 1 || unit > 6 {
		return eInvalidArg
	}
	return withRange(this, func(r *textRange, t fluidui.AccessibilityTextSnapshot) uintptr {
		position, moved := moveOffset(t, endpoint(r, which), int(unit), int(int32(count)))
		if which == 0 {
			r.start = position
			r.end = max(r.end, position)
		} else {
			r.end = position
			r.start = min(r.start, position)
		}
		*(*int32)(unsafe.Pointer(out)) = int32(moved)
		return sOK
	})
}
func rangeMoveByRange(this, which, other, otherWhich uintptr) uintptr {
	if which > 1 || otherWhich > 1 {
		return eInvalidArg
	}
	return withRange(this, func(r *textRange, t fluidui.AccessibilityTextSnapshot) uintptr {
		o := rangeLookup(other)
		if o == nil || o.owner != r.owner {
			return eInvalidArg
		}
		position := min(max(endpoint(o, otherWhich), 0), t.Length())
		if which == 0 {
			r.start = position
			r.end = max(position, r.end)
		} else {
			r.end = position
			r.start = min(position, r.start)
		}
		return sOK
	})
}
func rangeSelect(this uintptr) uintptr {
	return withRange(this, func(r *textRange, _ fluidui.AccessibilityTextSnapshot) uintptr {
		return queueCommand(r.owner, fluidui.AccessibilityRequest{Action: fluidui.AccessibilitySetSelection, Start: r.start, End: r.end})
	})
}
func rangeRemoveSelection(this uintptr) uintptr {
	return withRange(this, func(r *textRange, t fluidui.AccessibilityTextSnapshot) uintptr {
		return queueCommand(r.owner, fluidui.AccessibilityRequest{Action: fluidui.AccessibilitySetSelection, Start: t.Caret, End: t.Caret})
	})
}
func rangeScroll(this, align uintptr) uintptr {
	return withRange(this, func(r *textRange, _ fluidui.AccessibilityTextSnapshot) uintptr {
		return queueCommand(r.owner, fluidui.AccessibilityRequest{Action: fluidui.AccessibilityScrollIntoView, Start: r.start, End: r.end})
	})
}
func rangeChildren(this, out uintptr) uintptr {
	return withRange(this, func(_ *textRange, _ fluidui.AccessibilityTextSnapshot) uintptr { return putUnknownArray(out, nil) })
}

func (n *nativeAdapter) screenBounds(b fluidui.Rect) [4]float64 {
	return [4]float64{float64(n.origin.X) + b.X*n.scale, float64(n.origin.Y) + b.Y*n.scale, b.W * n.scale, b.H * n.scale}
}

// Adjust retained text ranges when publication replaces part of a document.
// Endpoints before/after an edit retain their logical attachment; endpoints
// within replaced content collapse to the replacement boundary.
func (n *nativeAdapter) rebaseTextRanges(before, after *snapshot) {
	ranges.Lock()
	defer ranges.Unlock()
	for _, r := range ranges.values {
		if r.owner.native != n || !r.owner.active {
			continue
		}
		old, next := before.nodes[r.owner.id].Text, after.nodes[r.owner.id].Text
		if old == nil || next == nil || old.Value == next.Value {
			continue
		}
		a, b := []rune(old.Value), []rune(next.Value)
		prefix := 0
		for prefix < min(len(a), len(b)) && a[prefix] == b[prefix] {
			prefix++
		}
		oldEnd, newEnd := len(a), len(b)
		for oldEnd > prefix && newEnd > prefix && a[oldEnd-1] == b[newEnd-1] {
			oldEnd--
			newEnd--
		}
		adjust := func(offset int) int {
			if offset <= prefix {
				return offset
			}
			if offset >= oldEnd {
				return offset + newEnd - oldEnd
			}
			return newEnd
		}
		r.start, r.end = adjust(r.start), adjust(r.end)
	}
}
