package accessibility

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"strings"
	"testing"
)

func node(t *testing.T, d *Demo, id string) fluidui.AccessibilityNode {
	t.Helper()
	for _, n := range d.UI.AccessibilityTree() {
		if n.WidgetID == id {
			return n
		}
	}
	t.Fatalf("missing semantic node %s", id)
	return fluidui.AccessibilityNode{}
}
func activate(t *testing.T, d *Demo, id string) {
	t.Helper()
	if !d.UI.PerformAccessibilityAction(node(t, d, id).ID, fluidui.AccessibilityActivate) {
		t.Fatalf("action refused: %s", id)
	}
	d.Refresh()
}
func TestDemoSemanticActionsAndStaleIdentity(t *testing.T) {
	d, err := New()
	if err != nil {
		t.Fatal(err)
	}
	initial := node(t, d, "play")
	if initial.Name != "Play preview" {
		t.Fatal(initial)
	}
	activate(t, d, "play")
	if !d.Playing {
		t.Fatal("play action did not update model")
	}
	activate(t, d, "disable")
	if d.UI.PerformAccessibilityAction(initial.ID, fluidui.AccessibilityActivate) {
		t.Fatal("disabled play accepted action")
	}
	activate(t, d, "disable")
	activate(t, d, "remove")
	if d.UI.PerformAccessibilityAction(initial.ID, fluidui.AccessibilityActivate) {
		t.Fatal("removed play accepted action")
	}
	activate(t, d, "remove")
	if node(t, d, "play").ID == initial.ID {
		t.Fatal("restored control reused retired semantic identity")
	}
	activate(t, d, "play")
	if d.Playing {
		t.Fatal("restored callback missing")
	}
	activate(t, d, "rename")
	volume := node(t, d, "volume")
	if volume.Name != "Playback level" || volume.Description == "" {
		t.Fatal(volume)
	}
	if !d.UI.PerformAccessibilityAction(volume.ID, fluidui.AccessibilityIncrement) || node(t, d, "volume").Range.Value != 55 {
		t.Fatal("range action failed")
	}
	for _, n := range d.UI.AccessibilityTree() {
		if strings.HasPrefix(n.WidgetID, "state-") || n.WidgetID == "inspector" {
			t.Fatal("developer inspector duplicated reader content")
		}
	}
}
func TestDemoKeyboardAndRefresh(t *testing.T) {
	d, err := New()
	if err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyTab, false)
	if !node(t, d, "settings").Focused {
		t.Fatal("first Tab did not focus settings group")
	}
	d.UI.KeyDown(fluidui.KeyTab, false)
	if !node(t, d, "play").Focused {
		t.Fatal("Tab did not enter settings controls")
	}
	d.UI.KeyDown(fluidui.KeySpace, false)
	if !d.Playing || !d.Refresh() {
		t.Fatal("keyboard play did not refresh")
	}
	if d.Refresh() {
		t.Fatal("idle refresh reports changes")
	}
	d.UI.KeyDown(fluidui.KeyTab, false)
	d.UI.KeyDown(fluidui.KeySpace, false)
	if node(t, d, "duck").Checked != fluidui.AccessibilityTrue {
		t.Fatal("keyboard switch failed")
	}
}

func TestDemoFocusRevealsClippedGroupContent(t *testing.T) {
	d, err := New()
	if err != nil {
		t.Fatal(err)
	}
	group := node(t, d, "settings")
	initial := node(t, d, "reveal")
	if group.Name != "Preview settings" || group.Role != fluidui.AccessibilityGroup || group.Description == "" || initial.Parent != group.ID || !initial.Offscreen {
		t.Fatalf("missing named group or offscreen child: %+v %+v", group, initial)
	}
	if !d.UI.PerformAccessibilityAction(initial.ID, fluidui.AccessibilityFocus) {
		t.Fatal("offscreen focus refused")
	}
	d.Layout(1000, 720) // The host lays out again on every update.
	after := node(t, d, "reveal")
	if after.Offscreen || !after.Focused || after.ID != initial.ID || after.VisibleBounds != after.Bounds {
		t.Fatalf("focus did not fully reveal the stable target: %+v", after)
	}
	activate(t, d, "reveal")
	if !strings.Contains(d.lastEvent, "reveal • click") {
		t.Fatal("revealed action did not run")
	}
	if err := d.UI.ScrollTo("settings", 0, 380); err != nil {
		t.Fatal(err)
	}
	if !d.UI.FocusWidget("play") || node(t, d, "play").Offscreen {
		t.Fatal("focus did not reveal the first control again")
	}
	for _, id := range []string{"duck", "remember", "volume", "reveal"} {
		d.UI.KeyDown(fluidui.KeyTab, false)
		if n := node(t, d, id); !n.Focused || n.Offscreen {
			t.Fatalf("keyboard did not reveal %s: %+v", id, n)
		}
	}
	// A partially clipped control reports only the visible rectangle.
	play := d.widgets["play"].Bounds
	if err := d.UI.ScrollTo("settings", 0, play.Y+play.H/2); err != nil {
		t.Fatal(err)
	}
	n := node(t, d, "play")
	if n.Offscreen || n.VisibleBounds.H <= 0 || n.VisibleBounds.H >= n.Bounds.H {
		t.Fatalf("partial clipping missing from snapshot: %+v", n)
	}
}

func TestVolumeValueTextAndInspector(t *testing.T) {
	d, err := New()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		value float64
		text  string
	}{{50, "50 percent"}, {55, "55 percent"}, {0, "Muted"}} {
		d.widgets["volume"].Value = tc.value
		d.Refresh()
		if n := node(t, d, "volume"); n.ValueText != tc.text || n.Range.Value != tc.value {
			t.Fatalf("volume semantics: %+v", n)
		}
		if !strings.Contains(d.widgets["state-volume"].Text, tc.text) {
			t.Fatal("inspector lacks formatted value")
		}
	}
}

func TestDemoDisclosureRetainsStateAndRestoresFocus(t *testing.T) {
	d, err := New()
	if err != nil {
		t.Fatal(err)
	}
	trigger := node(t, d, "advanced-trigger")
	if trigger.Expanded != fluidui.AccessibilityFalse {
		t.Fatal("disclosure must start collapsed", trigger)
	}
	for _, n := range d.UI.AccessibilityTree() {
		if n.WidgetID == "normalize" {
			t.Fatal("collapsed child exposed")
		}
	}
	d.UI.FocusWidget("advanced-trigger")
	d.UI.KeyDown(fluidui.KeyTab, false)
	if !node(t, d, "disable").Focused {
		t.Fatal("Tab did not skip collapsed content")
	}
	d.UI.FocusWidget("advanced-trigger")
	d.UI.KeyDown(fluidui.KeySpace, false)
	d.Refresh()
	if node(t, d, "advanced-trigger").Expanded != fluidui.AccessibilityTrue {
		t.Fatal("Space did not expand disclosure")
	}
	d.UI.KeyDown(fluidui.KeyTab, false)
	initial := node(t, d, "normalize")
	if !initial.Focused || initial.Offscreen || initial.VisibleBounds != initial.Bounds {
		t.Fatal("Tab did not reveal nested control", initial)
	}
	activate(t, d, "normalize")
	activate(t, d, "advanced-trigger")
	if !node(t, d, "advanced-trigger").Focused || d.UI.PerformAccessibilityAction(initial.ID, fluidui.AccessibilityActivate) {
		t.Fatal("collapse failed to restore focus or reject hidden action")
	}
	activate(t, d, "advanced-trigger")
	if n := node(t, d, "normalize"); n.ID != initial.ID || n.Checked != fluidui.AccessibilityTrue {
		t.Fatal("reopening lost identity or value", n)
	}
	if d.Refresh() {
		t.Fatal("idle disclosure refresh requests paint")
	}
}

func TestDemoDisclosureResize(t *testing.T) {
	d, err := New()
	if err != nil {
		t.Fatal(err)
	}
	activate(t, d, "advanced-trigger")
	for _, width := range []int{960, 1200, 1000} {
		d.Layout(width, 720)
		if err := d.UI.Layout(d.UI.Viewport); err != nil {
			t.Fatal(err)
		}
		if !d.UI.FocusWidget("normalize") {
			t.Fatal("nested control not focusable")
		}
		n := node(t, d, "normalize")
		if n.Bounds.W != 22 || n.Bounds.H != 22 || n.VisibleBounds != n.Bounds || n.Offscreen {
			t.Fatalf("resize lost control geometry at %d: %+v", width, n)
		}
	}
}
