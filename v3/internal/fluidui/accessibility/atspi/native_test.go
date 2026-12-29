//go:build linux

package atspi

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// This test requires an actual session accessibility bus. It uses an independent
// bus client and gdbus, rather than calling exported Go methods directly.
func TestNativeRegistrationLifecycle(t *testing.T) {
	if os.Getenv("FLUIDUI_ATSPI_NATIVE") != "1" {
		t.Skip("set FLUIDUI_ATSPI_NATIVE=1 in a desktop session to run the native D-Bus probe")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	a, err := New(Options{Name: "FluidUI AT-SPI probe", Geometry: Geometry{X: 100, Y: 200, Width: 400, Height: 300, Scale: 2, ScreenCoordinates: true}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close() })
	session, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	var address string
	if err := session.Object("org.a11y.Bus", "/org/a11y/bus").CallWithContext(ctx, "org.a11y.Bus.GetAddress", 0).Store(&address); err != nil {
		t.Fatal(err)
	}
	client, err := dbus.Connect(address)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	checkNativeWindowActivation(t, ctx, a, client)
	checkNativeAddedFocus(t, ctx, a, client)
	checkNativeCollectionAttributes(t, ctx, a, client)
	checkNativeCapabilityChanges(t, ctx, a, client)
	checkNativeAnnouncementSources(t, ctx, a, client)
	if err := client.AddMatchSignal(dbus.WithMatchSender(a.BusName()), dbus.WithMatchInterface("org.a11y.atspi.Event.Object")); err != nil {
		t.Fatal(err)
	}
	signals := make(chan *dbus.Signal, 64)
	client.Signal(signals)
	defer client.RemoveSignal(signals)
	registry := client.Object("org.a11y.atspi.Registry", rootPath)
	registered := func() bool {
		var children []reference
		if err := registry.CallWithContext(ctx, accessibleInterface+".GetChildren", 0).Store(&children); err != nil {
			t.Fatal(err)
		}
		for _, child := range children {
			if child == a.ref(rootPath) {
				return true
			}
		}
		return false
	}
	if !registered() {
		t.Fatal("application was not registered in the desktop accessible tree")
	}

	textNode := textTestNode()
	textNode.Actions |= fluidui.AccessibilityCopyText | fluidui.AccessibilityCutText | fluidui.AccessibilityPasteText
	if err := a.Publish([]fluidui.AccessibilityNode{textNode}); err != nil {
		t.Fatal(err)
	}
	var textValue string
	if err := client.Object(a.BusName(), nodePath(1)).CallWithContext(ctx, textInterface+".GetText", 0, int32(1), int32(2)).Store(&textValue); err != nil || textValue != "😀" {
		t.Fatalf("native text: %q %v", textValue, err)
	}
	var accepted bool
	if err := client.Object(a.BusName(), nodePath(1)).CallWithContext(ctx, textInterface+".SetSelection", 0, int32(0), int32(0), int32(3)).Store(&accepted); err != nil || !accepted {
		t.Fatalf("native selection: %v %v", accepted, err)
	}
	command := <-a.pending
	if command.command == nil || command.command.End != 3 {
		t.Fatal("native selection payload", command)
	}
	var legacyStart, legacyEnd int32
	if err := client.Object(a.BusName(), nodePath(1)).CallWithContext(ctx, textInterface+".GetTextAtOffset", 0, int32(1), uint32(0)).Store(&textValue, &legacyStart, &legacyEnd); err != nil || textValue != "😀" || legacyStart != 1 || legacyEnd != 2 {
		t.Fatal("native legacy range", textValue, legacyStart, legacyEnd, err)
	}
	copyCall := client.Object(a.BusName(), nodePath(1)).CallWithContext(ctx, editableTextInterface+".CopyText", 0, int32(1), int32(2))
	if copyCall.Err != nil || len(copyCall.Body) != 0 {
		t.Fatal("CopyText wire signature", copyCall.Err, copyCall.Body)
	}
	command = <-a.pending
	if command.command == nil || command.command.Action != fluidui.AccessibilityCopyText || command.command.End != 2 {
		t.Fatal("native clipboard payload", command)
	}
	if err := a.PublishAnnouncements([]fluidui.AccessibilityAnnouncement{{Sequence: 1, Text: "Text ready"}}); err != nil {
		t.Fatal(err)
	}
	if err := a.Publish(nil); err != nil {
		t.Fatal(err)
	}
	nodes := testNodes()
	if err := a.Publish(nodes); err != nil {
		t.Fatal(err)
	}
	var items []cacheItem
	if err := client.Object(a.BusName(), cachePath).CallWithContext(ctx, cacheInterface+".GetItems", 0).Store(&items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 5 || items[0].Role != 75 || items[1].Role != 23 || items[3].Name != "Enabled" || items[3].Parent != a.ref(nodePath(1)) {
		t.Fatalf("native cache: %#v", items)
	}
	// gdbus is an independent GLib implementation of the D-Bus wire protocol.
	out, err := exec.CommandContext(ctx, "gdbus", "call", "--address", address, "--dest", a.BusName(), "--object-path", string(nodePath(2)), "--method", propertiesInterface+".Get", accessibleInterface, "Name").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "Enabled") {
		t.Fatalf("external gdbus probe: %s, %v", out, err)
	}
	button := client.Object(a.BusName(), nodePath(2))
	var bounds rectangle
	if err := button.CallWithContext(ctx, componentInterface+".GetExtents", 0, uint32(0)).Store(&bounds); err != nil || bounds != (rectangle{160, 280, 160, 40}) {
		t.Fatalf("native extents %v, %v", bounds, err)
	}
	var queued bool
	if err := button.CallWithContext(ctx, actionInterface+".DoAction", 0, int32(0)).Store(&queued); err != nil || !queued {
		t.Fatalf("native action %v, %v", queued, err)
	}
	provider := &testProvider{}
	if len(provider.calls) != 0 || a.DrainActions(provider) != 1 {
		t.Fatal("native action was not marshalled to DrainActions")
	}
	nodes[1].Focused = true
	nodes[1].Checked = fluidui.AccessibilityTrue
	nodes[1].Name = "Enabled now"
	if err := a.Publish(nodes); err != nil {
		t.Fatal(err)
	}
	focused, checked, renamed := false, false, false
	timeout := time.NewTimer(2 * time.Second)
	defer timeout.Stop()
	for !focused || !checked || !renamed {
		select {
		case signal := <-signals:
			if signal.Path != nodePath(2) || len(signal.Body) != 5 {
				continue
			}
			if signal.Name == "org.a11y.atspi.Event.Object.StateChanged" && signal.Body[1] == int32(1) {
				if signal.Body[0] == "focused" {
					focused = true
				}
				if signal.Body[0] == "checked" {
					checked = true
				}
			}
			if signal.Name == "org.a11y.atspi.Event.Object.PropertyChange" && signal.Body[0] == "accessible-name" {
				renamed = true
			}
		case <-timeout.C:
			t.Fatalf("native notifications: focused=%v checked=%v renamed=%v", focused, checked, renamed)
		}
	}
	// A queued request cannot act on an object removed before the next update.
	if err := button.CallWithContext(ctx, actionInterface+".DoAction", 0, int32(0)).Store(&queued); err != nil || !queued {
		t.Fatalf("queue before remove: %v, %v", queued, err)
	}
	if err := a.Publish([]fluidui.AccessibilityNode{nodes[0], nodes[2]}); err != nil {
		t.Fatal(err)
	}
	if count := a.DrainActions(provider); count != 0 {
		t.Fatalf("removed object accepted %d queued actions", count)
	}
	if err := button.CallWithContext(ctx, actionInterface+".DoAction", 0, int32(0)).Err; err == nil {
		t.Fatal("stale D-Bus object remained callable")
	}
	if err := a.Publish(nodes); err != nil {
		t.Fatalf("same retained widget could not reappear: %v", err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	if err := a.Publish(nil); err != ErrClosed {
		t.Fatalf("publish after close = %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for registered() {
		if time.Now().After(deadline) {
			t.Fatal("closed application remained registered")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestNativeLibAtspiTraversal(t *testing.T) {
	if os.Getenv("FLUIDUI_ATSPI_NATIVE") != "1" {
		t.Skip("set FLUIDUI_ATSPI_NATIVE=1 to run the libatspi client probe")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	check := `import gi; gi.require_version("Atspi", "2.0"); from gi.repository import Atspi`
	if err := exec.CommandContext(ctx, "python3", "-c", check).Run(); err != nil {
		t.Skip("optional Python GI Atspi binding is unavailable")
	}
	a, err := New(Options{Name: "FluidUI libatspi probe", Geometry: Geometry{X: 100, Y: 200, Width: 400, Height: 300, Scale: 2, ScreenCoordinates: true}})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if err := a.Publish(testNodes()); err != nil {
		t.Fatal(err)
	}
	// Exercise GNOME's client-side cache and interface discovery. Direct D-Bus
	// calls alone cannot catch assumptions made by the actual libatspi client.
	script := check + `
desktop = Atspi.get_desktop(0)
apps = [desktop.get_child_at_index(i) for i in range(desktop.get_child_count())]
app = next(a for a in apps if a.get_name() == "FluidUI libatspi probe")
assert app.get_role() == Atspi.Role.APPLICATION
window = app.get_child_at_index(0)
assert window.get_role() == Atspi.Role.FRAME
group = window.get_child_at_index(0)
assert group.get_name() == "Settings"
button = group.get_child_at_index(0)
assert button.get_name() == "Enabled"
assert button.get_role() == Atspi.Role.CHECK_BOX
assert button.get_parent().get_name() == "Settings"
assert button.get_state_set().contains(Atspi.StateType.CHECKABLE)
component = button.get_component_iface()
bounds = component.get_extents(Atspi.CoordType.SCREEN)
assert (bounds.x, bounds.y, bounds.width, bounds.height) == (160, 280, 160, 40)
assert component.grab_focus()
action = button.get_action_iface()
assert action.get_n_actions() == 1
assert action.do_action(0)
slider = group.get_child_at_index(1)
value = slider.get_value_iface()
assert value.get_current_value() == 50
assert value.get_minimum_value() == 0
assert value.get_maximum_value() == 100
print("libatspi traversal, cached properties, geometry, focus, activation, and range passed")
`
	out, err := exec.CommandContext(ctx, "python3", "-c", script).CombinedOutput()
	if err != nil {
		t.Fatalf("libatspi probe: %s, %v", out, err)
	}
	if count := a.DrainActions(&testProvider{}); count != 2 {
		t.Fatalf("libatspi focus/activation requests = %d; want 2", count)
	}
	t.Log(strings.TrimSpace(string(out)))
}

func TestNativeRetainedWidgetVisibilityCycles(t *testing.T) {
	if os.Getenv("FLUIDUI_ATSPI_NATIVE") != "1" {
		t.Skip("set FLUIDUI_ATSPI_NATIVE=1 to run the retained UI visibility probe")
	}
	for _, mode := range []string{"hidden", "inert", "semantic-hidden", "collapse", "modal"} {
		t.Run(mode, func(t *testing.T) {
			view := fluidui.NewUI()
			parent := &fluidui.Widget{ID: "parent", Kind: fluidui.FlexKind}
			button := &fluidui.Widget{ID: "button", Parent: parent.ID, Kind: fluidui.ButtonKind, Text: "Retained action"}
			clicks := 0
			button.OnEvent = func(event fluidui.Event) {
				if event.Type == fluidui.Click {
					clicks++
				}
			}
			if mode == "collapse" {
				parent.Kind, parent.Open = fluidui.CollapsibleKind, true
			}
			if err := view.Add(parent); err != nil {
				t.Fatal(err)
			}
			if mode == "collapse" {
				if err := view.Add(&fluidui.Widget{ID: "content", Parent: parent.ID, Kind: fluidui.CollapsibleContentKind}); err != nil {
					t.Fatal(err)
				}
				button.Parent = "content"
			}
			if err := view.Add(button); err != nil {
				t.Fatal(err)
			}
			if mode == "modal" {
				if err := view.Add(&fluidui.Widget{ID: "dialog", Kind: fluidui.DialogKind, HideClose: true, Bounds: fluidui.Rect{W: 200, H: 100}}); err != nil {
					t.Fatal(err)
				}
				if err := view.Add(&fluidui.Widget{ID: "inside", Parent: "dialog", Kind: fluidui.ButtonKind}); err != nil {
					t.Fatal(err)
				}
			}
			a, err := New(Options{Name: "FluidUI visibility probe", Geometry: Geometry{Width: 400, Height: 300}})
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			publish := func() []fluidui.AccessibilityNode {
				t.Helper()
				if err := view.Layout(fluidui.Rect{W: 400, H: 300}); err != nil {
					t.Fatal(err)
				}
				nodes := view.AccessibilityTree()
				if err := a.Publish(nodes); err != nil {
					t.Fatal(err)
				}
				return nodes
			}
			var id fluidui.AccessibilityID
			for _, node := range publish() {
				if node.WidgetID == "button" {
					id = node.ID
				}
			}
			if id == 0 {
				t.Fatal("missing button")
			}
			object := a.conn.Object(a.BusName(), nodePath(id))
			queue := func() {
				t.Helper()
				var accepted bool
				if err := object.Call(actionInterface+".DoAction", 0, int32(0)).Store(&accepted); err != nil || !accepted {
					t.Fatalf("queue action: %v, %v", accepted, err)
				}
			}
			queue()
			setVisible := func(visible bool) {
				t.Helper()
				switch mode {
				case "hidden":
					parent.Hidden = !visible
				case "inert":
					parent.Inert = !visible
				case "semantic-hidden":
					parent.Accessibility = &fluidui.AccessibilityOptions{Hidden: !visible}
				case "collapse":
					if err := view.SetCollapsibleOpen(parent.ID, visible); err != nil {
						t.Fatal(err)
					}
				case "modal":
					var err error
					if visible {
						err = view.CloseOverlay("dialog")
					} else {
						err = view.OpenOverlay("dialog")
					}
					if err != nil {
						t.Fatal(err)
					}
				}
			}
			setVisible(false)
			for _, node := range publish() {
				if node.ID == id {
					t.Fatal("filtered node remained in snapshot")
				}
			}
			if err := object.Call(actionInterface+".DoAction", 0, int32(0)).Err; err == nil {
				t.Fatal("absent node accepted D-Bus call")
			}
			setVisible(true)
			var restored fluidui.AccessibilityID
			for _, node := range publish() {
				if node.WidgetID == "button" {
					restored = node.ID
				}
			}
			if restored != id {
				t.Fatalf("temporary visibility changed retained identity: %d -> %d", id, restored)
			}
			if count := a.DrainActions(view); count != 0 || clicks != 0 {
				t.Fatalf("request crossed visibility cycle: %d / %d", count, clicks)
			}
			queue()
			if count := a.DrainActions(view); count != 1 || clicks != 1 {
				t.Fatalf("restored widget action failed: %d / %d", count, clicks)
			}
			if err := view.Replace("button", &fluidui.Widget{Kind: fluidui.ButtonKind, Text: "Replacement"}); err != nil {
				t.Fatal(err)
			}
			for _, node := range publish() {
				if node.WidgetID == "button" && node.ID == id {
					t.Fatal("replacement reused retained identity")
				}
			}
			if err := object.Call(actionInterface+".DoAction", 0, int32(0)).Err; err == nil {
				t.Fatal("old object reached replacement")
			}
		})
	}
}
