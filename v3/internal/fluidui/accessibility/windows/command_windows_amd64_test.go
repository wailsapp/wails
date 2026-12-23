//go:build windows && amd64

package windows

import (
	"testing"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/fluidui/accessibility/internal/commandfixture"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	win "golang.org/x/sys/windows"
)

func TestNativeCommandResultsThroughUIA(t *testing.T) {
	a, _ := nativeTestAdapter(t)
	f, err := commandfixture.New()
	if err != nil {
		t.Fatal(err)
	}
	publish := func() {
		t.Helper()
		if err := a.Publish(f.UI.AccessibilityTree()); err != nil {
			t.Fatal(err)
		}
	}
	find := func(id string) fluidui.AccessibilityNode {
		t.Helper()
		node, ok := f.Find(id)
		if !ok {
			t.Fatalf("missing command node %s", id)
		}
		return node
	}
	publish()
	save := find(commandfixture.RowID("save"))
	e := a.native.elements[save.ID]
	e.addRef()
	defer e.release()
	var role variant
	if hr := callCOM(e.address(simpleInterface), 5, 30003, uintptr(unsafe.Pointer(&role))); hr != sOK || role.kind != 3 || int32(role.data[0]) != 50007 {
		t.Fatalf("native command result role: %#x %+v", hr, role)
	}
	var selectionPattern, invokePattern uintptr
	if hr := callCOM(e.address(simpleInterface), 4, 10010, uintptr(unsafe.Pointer(&selectionPattern))); hr != sOK || selectionPattern == 0 {
		t.Fatalf("UIA SelectionItem pattern: %#x %#x", hr, selectionPattern)
	}
	defer callCOM(selectionPattern, 2)
	if hr := callCOM(e.address(simpleInterface), 4, 10000, uintptr(unsafe.Pointer(&invokePattern))); hr != sOK || invokePattern == 0 {
		t.Fatalf("UIA Invoke pattern: %#x %#x", hr, invokePattern)
	}
	defer callCOM(invokePattern, 2)
	var selected int32
	if hr := callCOM(selectionPattern, 6, uintptr(unsafe.Pointer(&selected))); hr != sOK || selected != 0 {
		t.Fatalf("initial UIA selected state: %#x %d", hr, selected)
	}
	if hr := callCOM(selectionPattern, 3); hr != sOK || f.Owner.Command.Selected != "open" || f.UI.Focused() != "" || len(f.Invoked) != 0 {
		t.Fatalf("UIA selection was not deferred: %#x", hr)
	}
	if a.DrainActions(f.UI) != 1 || f.Owner.Command.Selected != "save" || f.UI.Focused() != "" || len(f.Invoked) != 0 {
		t.Fatal("UIA selection did not select without focusing/invoking")
	}
	publish()
	if hr := callCOM(selectionPattern, 6, uintptr(unsafe.Pointer(&selected))); hr != sOK || selected != 1 {
		t.Fatalf("UIA selected state after Select: %#x %d", hr, selected)
	}
	if hr := callCOM(e.address(fragmentInterface), 7); hr != sOK || a.DrainActions(f.UI) != 1 || f.UI.Focused() != commandfixture.SearchID || len(f.Invoked) != 0 {
		t.Fatalf("native result focus did not retain search editing: %#x", hr)
	}
	publish()
	search := find(commandfixture.SearchID)
	if !search.Focused || find(commandfixture.RowID("save")).Focused {
		t.Fatal("UIA focus did not retain exactly the real generated editor")
	}
	var name variant
	if hr := callCOM(a.native.elements[search.ID].address(simpleInterface), 5, 30005, uintptr(unsafe.Pointer(&name))); hr != sOK || name.kind != 8 {
		t.Fatalf("UIA search Name variant: %#x %+v", hr, name)
	}
	defer freeString.Call(name.data[0])
	if got := win.UTF16PtrToString((*uint16)(unsafe.Pointer(name.data[0]))); got != "Search commands" {
		t.Fatalf("UIA search has no component-owned name: %q", got)
	}
	if hr := callCOM(invokePattern, 3); hr != sOK || len(f.Invoked) != 0 || a.DrainActions(f.UI) != 1 || len(f.Invoked) != 1 || f.Invoked[0] != "save" {
		t.Fatalf("UIA invoke was not deferred exactly once: %#x %v", hr, f.Invoked)
	}
	if journal := f.UI.AccessibilityInvocations(0); len(journal) != 1 || journal[0].ID != save.ID || a.DrainActions(f.UI) != 0 {
		t.Fatalf("UIA invocation completion missing/duplicated: %+v", journal)
	}
	if hr := callCOM(invokePattern, 3); hr != sOK {
		t.Fatalf("queue before filter: %#x", hr)
	}
	if err := f.UI.SetCommandQuery("commands", "Open"); err != nil {
		t.Fatal(err)
	}
	if a.DrainActions(f.UI) != 0 || len(f.Invoked) != 1 {
		t.Fatal("filtered result accepted queued UIA invocation")
	}
	publish()
	if hr := callCOM(invokePattern, 3); hr != uiaUnavailable {
		t.Fatalf("retired filtered UIA provider remained callable: %#x", hr)
	}
	if err := f.UI.SetCommandQuery("commands", ""); err != nil {
		t.Fatal(err)
	}
	publish()
	locked := find(commandfixture.RowID("locked"))
	var pattern uintptr
	if hr := callCOM(a.native.elements[locked.ID].address(simpleInterface), 4, 10000, uintptr(unsafe.Pointer(&pattern))); hr != sOK || pattern != 0 {
		t.Fatalf("disabled result exposed UIA Invoke: %#x %#x", hr, pattern)
	}
	if hr := callCOM(a.native.elements[locked.ID].address(invokeInterface), 3); hr != uiaNotSupported {
		t.Fatalf("disabled result accepted direct Invoke ABI call: %#x", hr)
	}
	current := find(commandfixture.RowID("save"))
	if current.ID == save.ID {
		t.Fatal("filtered result reappeared with stale semantic identity")
	}
	if hr := callCOM(a.native.elements[current.ID].address(invokeInterface), 3); hr != sOK {
		t.Fatalf("queue before ancestor disabled: %#x", hr)
	}
	f.Owner.Disabled = true
	if a.DrainActions(f.UI) != 0 || len(f.Invoked) != 1 || len(f.UI.AccessibilityInvocations(0)) != 1 {
		t.Fatal("disabled owner accepted queued UIA invocation")
	}
	t.Log("UIA ABI verified: ListItem role, SelectionItem.Select/getter, generated-input focus, deferred Invoke exactly once, filter retirement and disabled row/owner rejection")
}
