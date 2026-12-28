//go:build windows && amd64

package windows

import (
	"math"
	"runtime"
	"syscall"
	"testing"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	win "golang.org/x/sys/windows"
)

func nativeTestAdapter(t *testing.T) (*Adapter, uintptr) {
	t.Helper()
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	ole32 := win.NewLazySystemDLL("ole32.dll")
	hr, _, _ := ole32.NewProc("CoInitializeEx").Call(0, 2)
	if int32(hr) < 0 {
		t.Fatalf("initialise COM: %#x", hr)
	}
	t.Cleanup(func() { ole32.NewProc("CoUninitialize").Call() })
	class := win.StringToUTF16Ptr("STATIC")
	name := win.StringToUTF16Ptr("FluidUI accessibility test")
	hwnd, _, err := user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(name)), 0x00cf0000, 0, 0, 300, 200, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatalf("create test HWND: %v", err)
	}
	t.Cleanup(func() { user32.NewProc("DestroyWindow").Call(hwnd) })
	a, err := New(hwnd)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := a.Close(); err != nil {
			t.Error(err)
		}
	})
	return a, hwnd
}

// Invoke through the ABI-visible vtable, not by calling the Go implementation.
//
//go:uintptrescapes
func callCOM(address uintptr, method int, args ...uintptr) uintptr {
	table := *(*uintptr)(unsafe.Pointer(address))
	entry := *(*uintptr)(unsafe.Pointer(table + uintptr(method)*unsafe.Sizeof(uintptr(0))))
	params := append([]uintptr{address}, args...)
	hr, _, _ := syscall.SyscallN(entry, params...)
	return uintptr(uint32(hr))
}

func TestNativeHiddenWidgetReappearsWithFreshProvider(t *testing.T) {
	a, _ := nativeTestAdapter(t)
	app := fluidui.NewUI()
	button := &fluidui.Widget{ID: "play", Kind: fluidui.ButtonKind, Text: "Play"}
	if err := app.Add(button); err != nil {
		t.Fatal(err)
	}
	if err := a.Publish(app.AccessibilityTree()); err != nil {
		t.Fatal(err)
	}
	id := app.AccessibilityTree()[0].ID
	old := a.native.elements[id]
	old.addRef()
	defer old.release()
	if hr := callCOM(old.address(invokeInterface), 3); hr != sOK {
		t.Fatalf("enqueue: %#x", hr)
	}
	button.Hidden = true
	if err := a.Publish(app.AccessibilityTree()); err != nil {
		t.Fatal(err)
	}
	button.Hidden = false
	if err := a.Publish(app.AccessibilityTree()); err != nil {
		t.Fatal(err)
	}
	if a.native.elements[id] == nil || a.native.elements[id] == old {
		t.Fatal("reappeared widget missing or resurrected stale provider")
	}
	if hr := callCOM(old.address(invokeInterface), 3); hr != uiaUnavailable {
		t.Fatalf("stale hidden provider: %#x", hr)
	}
	if a.DrainActions(app) != 0 {
		t.Fatal("reappearing widget revived old queued action")
	}
	if hr := callCOM(a.native.elements[id].address(invokeInterface), 3); hr != sOK || a.DrainActions(app) != 1 {
		t.Fatalf("new provider action: %#x", hr)
	}
}

func TestNativeIdentityActionsAndStaleProviders(t *testing.T) {
	a, _ := nativeTestAdapter(t)
	node := testNode(0x100000042, 0)
	if err := a.Publish([]fluidui.AccessibilityNode{node}); err != nil {
		t.Fatal(err)
	}
	e := a.native.elements[node.ID]
	e.addRef() // Simulate an accessibility client retaining a provider.
	defer e.release()
	var unknown uintptr
	if hr := callCOM(e.address(fragmentInterface), 0, uintptr(unsafe.Pointer(&iidUnknown)), uintptr(unsafe.Pointer(&unknown))); hr != sOK || unknown != e.address(simpleInterface) {
		t.Fatalf("IUnknown identity: %#x, %#x", hr, unknown)
	}
	callCOM(unknown, 2)
	var pattern uintptr
	if hr := callCOM(e.address(simpleInterface), 4, 10000, uintptr(unsafe.Pointer(&pattern))); hr != sOK || pattern == 0 {
		t.Fatalf("Invoke pattern: %#x", hr)
	}
	defer callCOM(pattern, 2)
	if hr := callCOM(pattern, 3); hr != sOK {
		t.Fatalf("Invoke: %#x", hr)
	}
	p := &testProvider{accept: true}
	if len(p.actions) != 0 || a.DrainActions(p) != 1 {
		t.Fatal("native callback did not defer the action")
	}
	node.Name = "Updated"
	if err := a.Publish([]fluidui.AccessibilityNode{node}); err != nil {
		t.Fatal(err)
	}
	if a.native.elements[node.ID] != e {
		t.Fatal("publication replaced a surviving COM identity")
	}
	if err := a.Publish(nil); err != nil {
		t.Fatal(err)
	}
	if hr := callCOM(pattern, 3); hr != uiaUnavailable {
		t.Fatalf("stale Invoke: %#x", hr)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	if hr := callCOM(pattern, 3); hr != uiaUnavailable {
		t.Fatalf("closed Invoke: %#x", hr)
	}
}

func TestNativePointCallbackAndReadOnlyRange(t *testing.T) {
	a, _ := nativeTestAdapter(t)
	node := testNode(1, 0)
	node.Role = fluidui.AccessibilitySlider
	node.Range = &fluidui.AccessibilityRange{Min: 0, Max: 100, Value: 42.5}
	if err := a.Publish([]fluidui.AccessibilityNode{node}); err != nil {
		t.Fatal(err)
	}
	root := a.native.elements[0]
	x := float64(a.native.origin.X) + 20*a.native.scale
	y := float64(a.native.origin.Y) + 20*a.native.scale
	var hit uintptr
	if hr := callCOM(root.address(rootInterface), 3, uintptr(math.Float64bits(x)), uintptr(math.Float64bits(y)), uintptr(unsafe.Pointer(&hit))); hr != sOK || hit != a.native.elements[1].address(fragmentInterface) {
		t.Fatalf("float ABI hit test: %#x, %#x", hr, hit)
	}
	callCOM(hit, 2)
	var pattern uintptr
	e := a.native.elements[1]
	if hr := callCOM(e.address(simpleInterface), 4, 10003, uintptr(unsafe.Pointer(&pattern))); hr != sOK || pattern == 0 {
		t.Fatalf("RangeValue pattern: %#x", hr)
	}
	defer callCOM(pattern, 2)
	var value float64
	var readOnly int32
	if hr := callCOM(pattern, 4, uintptr(unsafe.Pointer(&value))); hr != sOK || value != 42.5 {
		t.Fatalf("range value=%g HRESULT=%#x", value, hr)
	}
	if hr := callCOM(pattern, 5, uintptr(unsafe.Pointer(&readOnly))); hr != sOK || readOnly != 1 {
		t.Fatalf("range readOnly=%d HRESULT=%#x", readOnly, hr)
	}
	if hr := callCOM(pattern, 3, uintptr(math.Float64bits(55))); hr != eAccessDenied {
		t.Fatalf("read-only SetValue: %#x", hr)
	}
	if a.DrainActions(&testProvider{accept: true}) != 0 {
		t.Fatal("read-only SetValue queued an action")
	}
}

func TestNativeSubclassAttachmentAndDestroyCleanup(t *testing.T) {
	a, hwnd := nativeTestAdapter(t)
	if _, err := New(hwnd); err == nil {
		t.Fatal("allowed duplicate HWND attachment")
	}
	root := a.native.elements[0]
	root.addRef()
	defer root.release()
	objectID := int32(-25) // UiaRootObjectId
	ok, _, _ := user32.NewProc("SendMessageW").Call(hwnd, 0x003d, 0, uintptr(objectID))
	if ok == 0 {
		t.Fatal("WM_GETOBJECT did not return the UIA provider")
	}
	user32.NewProc("DestroyWindow").Call(hwnd)
	if !a.closed {
		t.Fatal("WM_NCDESTROY did not close the adapter")
	}
	if _, ok := hosts.Load(hwnd); ok {
		t.Fatal("destroyed HWND remains registered")
	}
	var options int32
	if hr := callCOM(root.address(simpleInterface), 3, uintptr(unsafe.Pointer(&options))); hr != uiaUnavailable {
		t.Fatalf("destroyed root remains available: %#x", hr)
	}
}

func TestNativeVariantABIAndProperties(t *testing.T) {
	if unsafe.Sizeof(variant{}) != 24 || unsafe.Offsetof(variant{}.data) != 8 {
		t.Fatal("VARIANT ABI mismatch")
	}
	a, _ := nativeTestAdapter(t)
	node := testNode(1, 0)
	node.Name = "Play 音楽"
	node.Checked = fluidui.AccessibilityTrue
	node.Role = fluidui.AccessibilityCheckbox
	if err := a.Publish([]fluidui.AccessibilityNode{node}); err != nil {
		t.Fatal(err)
	}
	e := a.native.elements[1]
	var value variant
	if hr := callCOM(e.address(simpleInterface), 5, 30005, uintptr(unsafe.Pointer(&value))); hr != sOK || value.kind != 8 {
		t.Fatalf("name variant: %#v / %#x", value, hr)
	}
	if got := win.UTF16PtrToString((*uint16)(unsafe.Pointer(value.data[0]))); got != node.Name {
		t.Fatalf("name=%q", got)
	}
	freeString.Call(value.data[0])
	if hr := callCOM(e.address(simpleInterface), 5, 30086, uintptr(unsafe.Pointer(&value))); hr != sOK || value.kind != 3 || value.data[0] != 1 {
		t.Fatalf("toggle state variant: %#v / %#x", value, hr)
	}
}

func TestNativeInvalidPublicationLeavesLiveSnapshotIntact(t *testing.T) {
	a, _ := nativeTestAdapter(t)
	nodes := []fluidui.AccessibilityNode{testNode(1, 0), testNode(2, 1)}
	if err := a.Publish(nodes); err != nil {
		t.Fatal(err)
	}
	nodes[0].Name = "Live"
	if err := a.Publish(nodes); err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	spare, live := a.spare, a.snapshot
	a.mu.Unlock()
	if spare == nil || spare == live || spare.node(1).Name != "" {
		t.Fatal("retired storage still holds published values")
	}
	nodes[0].Name = "Rejected"
	nodes[1].Bounds.X = math.NaN()
	if err := a.Publish(nodes); err == nil {
		t.Fatal("accepted invalid bounds on an unchanged tree")
	}
	a.mu.Lock()
	unchanged := a.snapshot == live && a.snapshot.node(1).Name == "Live"
	a.mu.Unlock()
	if !unchanged {
		t.Fatal("failed publication changed the live tree")
	}
	nodes[1].Bounds.X = 0
	if err := a.Publish(nodes); err != nil {
		t.Fatal(err)
	}
}

func TestNativeElementRegistrationFollowsExposure(t *testing.T) {
	e := newElement(nil, 10)
	if e.interfaces[0] != 0 {
		t.Fatal("pinned a provider before exposing it")
	}
	e.disconnect()
	if e.refs != 0 || e.interfaces[0] != 0 {
		t.Fatal("disconnect exposed an unused provider")
	}
	e = newElement(nil, 11)
	a := e.address(simpleInterface)
	b := e.address(fragmentInterface)
	if a != e.address(simpleInterface) || lookup(a) != e || lookup(b) != e {
		t.Fatal("unstable provider identity")
	}
	e.release()
	if lookup(a) != nil || lookup(b) != nil {
		t.Fatal("interfaces remained registered after release")
	}
}
