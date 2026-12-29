package fluiduidemo

import (
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func microControlsFixture(t *testing.T) *Demo {
	t.Helper()
	d := &Demo{UI: fluidui.NewUI()}
	d.UI.SetSkin(borealis.Skin())
	d.UI.Motion = borealis.Skin().Motion()
	// The native host supplies intrinsic text sizes through its renderer.
	d.UI.MeasureWidget = func(*fluidui.Widget) (float64, float64) { return 100, 32 }
	if err := d.UI.AddTree(fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column}, dynamicMicroControls(d)).ID("micro-fixture")); err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 1128, H: 800}); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestDynamicMicroControlsUseNativeKeyboardAndDraft(t *testing.T) {
	d := microControlsFixture(t)
	if err := d.UI.Focus("dynamic-micro-checkbox"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeySpace, false)
	if studyWidget(t, d, "dynamic-micro-checkbox").Checked {
		t.Fatal("checkbox did not use shared Space activation")
	}
	studyActivate(t, d, "dynamic-micro-switch")
	if studyWidget(t, d, "dynamic-micro-switch").Checked {
		t.Fatal("switch did not retain its new state")
	}
	if err := d.UI.Focus("dynamic-micro-radio::draft"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyRight, false)
	if d.UI.Focused() != "dynamic-micro-radio::final" || !studyWidget(t, d, "dynamic-micro-radio::final").Checked {
		t.Fatal("radio group did not use shared arrow navigation")
	}
	selectionDraft(t, d, "dynamic-micro-input", "Quarterly report")
	studyActivate(t, d, "dynamic-micro-apply")
	if got := studyWidget(t, d, "dynamic-micro-status").Text; got != "Applied: Quarterly report · final · without notes" {
		t.Fatal(got)
	}
	selectionDraft(t, d, "dynamic-micro-input", " ")
	studyActivate(t, d, "dynamic-micro-apply")
	if !studyWidget(t, d, "dynamic-micro-input").Invalid || d.UI.Focused() != "dynamic-micro-input" {
		t.Fatal("invalid draft did not retain native field focus")
	}
}

func TestDynamicMicroDisabledSamplesPreserveStateAndMoveUnavailableFocus(t *testing.T) {
	d := microControlsFixture(t)
	selectionDraft(t, d, "dynamic-micro-input", "Retained draft")
	// Activating through accessibility does not first focus the button.
	for _, node := range d.UI.AccessibilityTree() {
		if node.WidgetID == "dynamic-micro-disable" {
			if !d.UI.PerformAccessibilityAction(node.ID, fluidui.AccessibilityActivate) {
				t.Fatal("disable action unavailable to accessibility")
			}
		}
	}
	if d.UI.Focused() != "dynamic-micro-disable" {
		t.Fatal("disabled editor retained focus")
	}
	for _, id := range []string{"checkbox", "switch", "radio::draft", "radio::final", "input", "apply"} {
		if err := d.UI.Focus("dynamic-micro-" + id); err == nil {
			t.Fatal("disabled sample accepted focus", id)
		}
	}
	for _, node := range d.UI.AccessibilityTree() {
		if strings.HasPrefix(node.WidgetID, "dynamic-micro-") && node.WidgetID != "dynamic-micro-disable" && (node.Role == fluidui.AccessibilityCheckbox || node.Role == fluidui.AccessibilitySwitch || node.Role == fluidui.AccessibilityRadio || node.Role == fluidui.AccessibilityButton) && !node.Disabled {
			t.Fatal("disabled sample lost inherited accessible state", node.WidgetID)
		}
	}
	studyActivate(t, d, "dynamic-micro-disable")
	if got := studyWidget(t, d, "dynamic-micro-input").Text; got != "Retained draft" {
		t.Fatal("enable/disable replaced draft", got)
	}
	if err := d.UI.Focus("dynamic-micro-input"); err != nil {
		t.Fatal("re-enabled editor unreachable", err)
	}
}

func TestDynamicMicroControlsWrapAndKeepActionsVisible(t *testing.T) {
	d := microControlsFixture(t)
	for _, width := range []float64{1128, 320, 680} {
		if err := d.UI.Layout(fluidui.Rect{W: width, H: 1000}); err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{"checkbox", "switch", "radio::draft", "radio::final", "input", "apply", "disable"} {
			b, _ := d.UI.Bounds("dynamic-micro-" + id)
			if b.W <= 0 || b.H <= 0 || b.X < 0 || b.X+b.W > width+.1 {
				t.Fatalf("%s escaped %gpx preview: %+v", id, width, b)
			}
		}
	}
}

func TestDynamicControlsInstallOneMotionPolicyAndKeepGateState(t *testing.T) {
	d := &Demo{UI: fluidui.NewUI()}
	d.UI.ReducedMotion = true
	element := dynamicControls(d)
	if d.UI.Motion == nil || !d.UI.ReducedMotion {
		t.Fatal("demo did not install timing or overwrote reduced motion")
	}
	if err := d.UI.AddTree(element); err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 1440, H: 1000}); err != nil {
		t.Fatal(err)
	}
	if studyWidget(t, d, "dynamic-motion").Checked {
		t.Fatal("Animations gate does not reflect the supplied reduced-motion state")
	}
	policy := d.UI.Motion
	studyActivate(t, d, "dynamic-motion")
	if d.UI.ReducedMotion || d.UI.Motion != policy {
		t.Fatal("enabling animations replaced policy or left the gate disabled")
	}
	studyActivate(t, d, "dynamic-motion")
	if !d.UI.ReducedMotion || d.UI.Motion != policy {
		t.Fatal("disabling animations replaced policy or left the gate enabled")
	}
	custom := &fluidui.MotionTheme{Control: fluidui.Transition{Duration: .3}}
	other := &Demo{UI: fluidui.NewUI()}
	other.UI.Motion = custom
	dynamicControls(other)
	if other.UI.Motion != custom {
		t.Fatal("demo overwrote an explicit caller motion policy")
	}
}

func TestDynamicAnimationGateSettlesEffectsWhileWorkContinues(t *testing.T) {
	d, err := NewStudy(false, "dynamic")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.UI.Layout(fluidui.Rect{W: 1440, H: 1000}); err != nil {
		t.Fatal(err)
	}
	d.UI.Update(10 * time.Second)
	for _, id := range []string{"dynamic-selection-separate", "dynamic-linked-lock", "dynamic-editor-edit", "dynamic-operation-action"} {
		studyActivate(t, d, id)
	}
	d.UI.Update(10040 * time.Millisecond)
	studyActivate(t, d, "dynamic-motion")
	d.UI.Update(10050 * time.Millisecond)
	for _, id := range []string{"dynamic-selection", "dynamic-linked", "dynamic-editor"} {
		if pending := studyWidget(t, d, id).OnStepPending; pending != nil && pending() {
			t.Fatal("single gate left a decorative transition running", id)
		}
	}
	if !studyWidget(t, d, "dynamic-operation").OnStepPending() {
		t.Fatal("animation preference stopped the sample work")
	}
	d.UI.Update(12 * time.Second)
	if text := studyWidget(t, d, "dynamic-operation-action").Text; !strings.HasPrefix(text, "Preparing sample") {
		t.Fatal("real progress stopped when animations were disabled", text)
	}
	d.UI.Update(14 * time.Second)
	if text := studyWidget(t, d, "dynamic-operation-action").Text; text != "Show result" {
		t.Fatal("work did not finish with animations disabled", text)
	}
}
