//go:build windows && amd64

package windows

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	win "golang.org/x/sys/windows"
	"math"
	"runtime"
	"testing"
	"unsafe"
)

type requestRecorder struct {
	nodes    []fluidui.AccessibilityNode
	commands []fluidui.AccessibilityRequest
}

func (r *requestRecorder) AccessibilityTree() []fluidui.AccessibilityNode { return r.nodes }
func (r *requestRecorder) PerformAccessibilityAction(fluidui.AccessibilityID, fluidui.AccessibilityAction) bool {
	return false
}
func (r *requestRecorder) PerformAccessibilityRequest(command fluidui.AccessibilityRequest) bool {
	r.commands = append(r.commands, command)
	return true
}
func bstrText(t *testing.T, provider uintptr, method int, args ...uintptr) string {
	t.Helper()
	var bstr uintptr
	args = append(args, uintptr(unsafe.Pointer(&bstr)))
	if hr := callCOM(provider, method, args...); hr != sOK {
		t.Fatalf("BSTR callback %d: %#x", method, hr)
	}
	defer freeString.Call(bstr)
	return win.UTF16PtrToString((*uint16)(unsafe.Pointer(bstr)))
}
func TestNativeTextPatternsSelectionUnicodeAndRetirement(t *testing.T) {
	a, _ := nativeTestAdapter(t)
	n := testNode(7, 0)
	n.Role = fluidui.AccessibilityTextField
	n.Text = &fluidui.AccessibilityTextSnapshot{Value: "A😀B", Anchor: 1, Caret: 2, Boxes: []fluidui.AccessibilityTextBox{{Start: 0, End: 1, Bounds: fluidui.Rect{X: 10, Y: 10, W: 8, H: 20}}, {Start: 1, End: 2, Bounds: fluidui.Rect{X: 18, Y: 10, W: 16, H: 20}}}}
	n.Actions = fluidui.AccessibilityFocus | fluidui.AccessibilitySetSelection | fluidui.AccessibilitySetText | fluidui.AccessibilityReplaceText | fluidui.AccessibilityScrollIntoView
	if err := a.Publish([]fluidui.AccessibilityNode{n}); err != nil {
		t.Fatal(err)
	}
	e := a.native.elements[7]
	var value, text uintptr
	if hr := callCOM(e.address(simpleInterface), 4, 10002, uintptr(unsafe.Pointer(&value))); hr != sOK || value == 0 {
		t.Fatal("Value pattern missing")
	}
	defer callCOM(value, 2)
	if got := bstrText(t, value, 4); got != "A😀B" {
		t.Fatal(got)
	}
	if hr := callCOM(e.address(simpleInterface), 4, 10014, uintptr(unsafe.Pointer(&text))); hr != sOK || text == 0 {
		t.Fatal("Text pattern missing")
	}
	defer callCOM(text, 2)
	var document uintptr
	if hr := callCOM(text, 7, uintptr(unsafe.Pointer(&document))); hr != sOK || document == 0 {
		t.Fatalf("document range: %#x", hr)
	}
	defer callCOM(document, 2)
	unlimited := int32(-1)
	if got := bstrText(t, document, 12, uintptr(unlimited)); got != "A😀B" {
		t.Fatal("document text", got)
	}
	// Maximum length is UTF16 units and must not return half a surrogate pair.
	if got := bstrText(t, document, 12, 2); got != "A" {
		t.Fatal("UTF16 truncation", got)
	}
	pointMemory, pointPointer := alignedMemory(16)
	coordinates := a.native.screenBounds(n.Text.Boxes[1].Bounds)
	*(*[2]float64)(pointPointer) = [2]float64{coordinates[0] + 1, coordinates[1] + 1}
	var pointRange uintptr
	if hr := callCOM(text, 6, uintptr(pointPointer), uintptr(unsafe.Pointer(&pointRange))); hr != sOK || pointRange == 0 {
		t.Fatalf("range from point %#x", hr)
	}
	runtime.KeepAlive(pointMemory)
	if hr := callCOM(pointRange, 6, 0); hr != sOK {
		t.Fatalf("expand point range %#x", hr)
	}
	if got := bstrText(t, pointRange, 12, uintptr(unlimited)); got != "😀" {
		t.Fatal("point range", got)
	}
	callCOM(pointRange, 2)
	var selections uintptr
	if hr := callCOM(text, 3, uintptr(unsafe.Pointer(&selections))); hr != sOK || selections == 0 {
		t.Fatalf("selection array: %#x", hr)
	}
	defer destroyArray.Call(selections)
	var selected uintptr
	index := int32(0)
	hr, _, _ := oleaut32.NewProc("SafeArrayGetElement").Call(selections, uintptr(unsafe.Pointer(&index)), uintptr(unsafe.Pointer(&selected)))
	if uint32(hr) != 0 || selected == 0 {
		t.Fatalf("read selected range %#x", hr)
	}
	defer callCOM(selected, 2)
	if got := bstrText(t, selected, 12, uintptr(unlimited)); got != "😀" {
		t.Fatal("selection text", got)
	}
	if hr := callCOM(document, 17); hr != sOK {
		t.Fatalf("select range: %#x", hr)
	}
	provider := &requestRecorder{nodes: []fluidui.AccessibilityNode{n}}
	if a.DrainActions(provider) != 1 || provider.commands[0].Start != 0 || provider.commands[0].End != 3 {
		t.Fatal("selection request", provider.commands)
	}
	replacement := win.StringToUTF16Ptr("new😀")
	if hr := callCOM(value, 3, uintptr(unsafe.Pointer(replacement))); hr != sOK {
		t.Fatalf("value setter %#x", hr)
	}
	if a.DrainActions(provider) != 1 || provider.commands[1].Text != "new😀" {
		t.Fatal("set value request", provider.commands)
	}
	if err := a.Publish(nil); err != nil {
		t.Fatal(err)
	}
	if err := a.Publish([]fluidui.AccessibilityNode{n}); err != nil {
		t.Fatal(err)
	}
	var stale uintptr
	if hr := callCOM(document, 12, uintptr(unlimited), uintptr(unsafe.Pointer(&stale))); hr != uiaUnavailable {
		t.Fatalf("stale range revived %#x", hr)
	}
}
func TestNativeProtectedTextAndMalformedSnapshots(t *testing.T) {
	a, _ := nativeTestAdapter(t)
	n := testNode(9, 0)
	n.Role = fluidui.AccessibilityTextField
	n.Text = &fluidui.AccessibilityTextSnapshot{Value: "secret", Protected: true, Anchor: 1, Caret: 3}
	n.Actions = fluidui.AccessibilitySetText
	if err := a.Publish([]fluidui.AccessibilityNode{n}); err != nil {
		t.Fatal(err)
	}
	e := a.native.elements[9]
	var password variant
	if hr := callCOM(e.address(simpleInterface), 5, 30019, uintptr(unsafe.Pointer(&password))); hr != sOK || password.data[0] != 0xffff {
		t.Fatal("password property")
	}
	var pattern uintptr
	callCOM(e.address(simpleInterface), 4, 10014, uintptr(unsafe.Pointer(&pattern)))
	if pattern != 0 {
		t.Fatal("password exposes Text pattern")
	}
	var value uintptr
	callCOM(e.address(simpleInterface), 4, 10002, uintptr(unsafe.Pointer(&value)))
	defer callCOM(value, 2)
	var bstr uintptr
	if hr := callCOM(value, 4, uintptr(unsafe.Pointer(&bstr))); hr != eAccessDenied {
		t.Fatal("password read allowed")
	}
	if a.snapshot.nodes[9].Text.Value != "" || a.snapshot.nodes[9].Text.Caret != 0 {
		t.Fatal("password retained in native snapshot")
	}
	n.Text = &fluidui.AccessibilityTextSnapshot{Value: "a", Caret: 2}
	if err := a.Publish([]fluidui.AccessibilityNode{n}); err == nil {
		t.Fatal("malformed text snapshot accepted")
	}
	if err := a.PublishAnnouncements([]fluidui.AccessibilityAnnouncement{{Sequence: 1, Text: "Native text ready"}}); err != nil {
		t.Fatal(err)
	}
}

func TestNativeSelectionAndGridPatterns(t *testing.T) {
	a, _ := nativeTestAdapter(t)
	table := testNode(10, 0)
	table.Role = fluidui.AccessibilityTable
	table.RowCount = 1
	table.ColumnCount = 1
	row := testNode(11, 10)
	row.Role = fluidui.AccessibilityRow
	row.Selected = fluidui.AccessibilityTrue
	row.Actions = fluidui.AccessibilitySelect | fluidui.AccessibilityDeselect
	cell := testNode(12, 11)
	cell.Role = fluidui.AccessibilityCell
	cell.Selected = fluidui.AccessibilityTrue
	cell.Actions = fluidui.AccessibilitySelect
	if err := a.Publish([]fluidui.AccessibilityNode{table, row, cell}); err != nil {
		t.Fatal(err)
	}
	if v, _ := property(table, 30037); v.data[0] != 0xffff {
		t.Fatal("selection availability property missing")
	}
	if v, _ := property(cell, 30036); v.data[0] != 0xffff {
		t.Fatal("selection item availability property missing")
	}
	var grid uintptr
	callCOM(a.native.elements[10].address(simpleInterface), 4, 10006, uintptr(unsafe.Pointer(&grid)))
	if grid == 0 {
		t.Fatal("grid pattern missing")
	}
	defer callCOM(grid, 2)
	var target uintptr
	if hr := callCOM(grid, 3, 0, 0, uintptr(unsafe.Pointer(&target))); hr != sOK || target != a.native.elements[12].address(simpleInterface) {
		t.Fatalf("grid cell %#x %#x", hr, target)
	}
	defer callCOM(target, 2)
	var selection uintptr
	callCOM(a.native.elements[11].address(simpleInterface), 4, 10010, uintptr(unsafe.Pointer(&selection)))
	if selection == 0 {
		t.Fatal("selection item missing")
	}
	defer callCOM(selection, 2)
	var selected int32
	if hr := callCOM(selection, 6, uintptr(unsafe.Pointer(&selected))); hr != sOK || selected != 1 {
		t.Fatalf("selected state %#x %d", hr, selected)
	}
	if hr := callCOM(selection, 5); hr != sOK {
		t.Fatalf("deselect refused %#x", hr)
	}
	provider := &requestRecorder{}
	if a.DrainActions(provider) != 1 || provider.commands[0].Action != fluidui.AccessibilityDeselect {
		t.Fatal("selection queue", provider.commands)
	}
}

func TestNativeWritableRangeUsesFloatABI(t *testing.T) {
	a, _ := nativeTestAdapter(t)
	n := testNode(31, 0)
	n.Role = fluidui.AccessibilitySlider
	n.Range = &fluidui.AccessibilityRange{Min: 0, Max: 100, Value: 20}
	n.Actions = fluidui.AccessibilitySetValue
	if err := a.Publish([]fluidui.AccessibilityNode{n}); err != nil {
		t.Fatal(err)
	}
	var pattern uintptr
	callCOM(a.native.elements[31].address(simpleInterface), 4, 10003, uintptr(unsafe.Pointer(&pattern)))
	defer callCOM(pattern, 2)
	if hr := callCOM(pattern, 3, uintptr(math.Float64bits(37.5))); hr != sOK {
		t.Fatalf("writable range %#x", hr)
	}
	provider := &requestRecorder{}
	if a.DrainActions(provider) != 1 || provider.commands[0].Value != 37.5 {
		t.Fatal("floating-point setter ABI", provider.commands)
	}
}

func TestNativeAttributeSearchGapsAndScrollPatterns(t *testing.T) {
	a, hwnd := nativeTestAdapter(t)
	n := testNode(31, 0)
	n.Role = fluidui.AccessibilityTextArea
	n.Text = &fluidui.AccessibilityTextSnapshot{Value: "plain BOLD plain BOLD", Runs: []fluidui.AccessibilityTextRun{{Start: 6, End: 10, Attributes: map[string]string{"weight": "700"}}, {Start: 17, End: 21, Attributes: map[string]string{"weight": "700"}}}}
	n.Scroll = &fluidui.AccessibilityScroll{X: 0, Y: 50, MaxY: 400, ViewWidth: 200, ViewHeight: 100}
	n.Actions = fluidui.AccessibilitySetScroll | fluidui.AccessibilityScrollBy | fluidui.AccessibilityScrollIntoView
	if err := a.Publish([]fluidui.AccessibilityNode{n}); err != nil {
		t.Fatal(err)
	}
	e := a.native.elements[n.ID]
	document := newTextRange(e, 0, n.Text.Length())
	defer callCOM(document, 2)
	for _, test := range []struct {
		weight     int32
		backward   uintptr
		start, end int
	}{{700, 0, 6, 10}, {700, 1, 17, 21}, {400, 0, 0, 6}, {400, 1, 10, 17}} {
		value := intVariant(test.weight)
		var found uintptr
		if hr := callCOM(document, 7, 40007, uintptr(unsafe.Pointer(&value)), test.backward, uintptr(unsafe.Pointer(&found))); hr != sOK || found == 0 {
			t.Fatal("attribute search", hr, found)
		}
		r := rangeLookup(found)
		if r.start != test.start || r.end != test.end {
			t.Fatal(test, r.start, r.end)
		}
		callCOM(found, 2)
	}
	var mixed variant
	if hr := callCOM(document, 9, 40007, uintptr(unsafe.Pointer(&mixed))); hr != sOK || mixed.kind != 13 {
		t.Fatal("mixed formatted and default range", hr, mixed)
	}
	if mixed.data[0] != 0 {
		callCOM(mixed.data[0], 2)
	}
	var scroll uintptr
	if hr := callCOM(e.address(simpleInterface), 4, 10004, uintptr(unsafe.Pointer(&scroll))); hr != sOK || scroll == 0 {
		t.Fatal("scroll pattern missing", hr)
	}
	defer callCOM(scroll, 2)
	var percent float64
	if hr := callCOM(scroll, 6, uintptr(unsafe.Pointer(&percent))); hr != sOK || percent != 12.5 {
		t.Fatal("scroll percent", percent, hr)
	}
	wakes := 0
	a.SetWake(func() { a.mu.Lock(); wakes++; a.mu.Unlock() })
	if hr := callCOM(scroll, 4, uintptr(math.Float64bits(-1)), uintptr(math.Float64bits(75))); hr != sOK {
		t.Fatal("scroll percent setter ABI", hr)
	}
	recorder := &requestRecorder{}
	if a.DrainActions(recorder) != 1 || recorder.commands[0].Y != 300 || wakes != 1 {
		t.Fatal("scroll queue/wake", recorder.commands, wakes)
	}
	if hr := callCOM(scroll, 3, 2, 3); hr != sOK {
		t.Fatal(hr)
	}
	if a.DrainActions(recorder) != 1 || recorder.commands[1].Y != 90 {
		t.Fatal("large increment", recorder.commands)
	}
	old := a.snapshot
	user32.NewProc("SetWindowPos").Call(hwnd, 0, 40, 50, 320, 220, 0x0014)
	if err := a.RefreshGeometry(); err != nil || a.snapshot != old {
		t.Fatal("geometry refresh rebuilt semantics", err)
	}
	if a.native.origin.X == 0 {
		t.Fatal("geometry refresh lost movement")
	}
}
