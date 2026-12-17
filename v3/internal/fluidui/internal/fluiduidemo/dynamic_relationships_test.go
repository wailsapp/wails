package fluiduidemo

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func relationshipDemo(t *testing.T, build func(*Demo) dynamicExample) (*Demo, dynamicExample) {
	t.Helper()
	d := &Demo{UI: fluidui.NewUI(), dynamicLights: true, message: &fluidui.Widget{}}
	d.UI.SetSkin(borealis.Skin())
	// Production hosts measure text through their renderer. Supply intrinsic
	// leaf sizes for these headless layout/focus tests as the host would.
	d.UI.MeasureWidget = func(*fluidui.Widget) (float64, float64) { return 100, 32 }
	example := build(d)
	if err := d.UI.AddTree(example.element); err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 340, H: 340}); err != nil {
		t.Fatal(err)
	}
	return d, example
}

func relationshipText(t *testing.T, d *Demo, id, value string) {
	t.Helper()
	w := studyWidget(t, d, id)
	if err := d.UI.Focus(id); err != nil {
		t.Fatal(err)
	}
	if err := d.UI.SetSelection(id, 0, len([]rune(w.Text))); err != nil {
		t.Fatal(err)
	}
	if value == "" {
		d.UI.KeyDown(fluidui.KeyBackspace, false)
		d.UI.KeyUp(fluidui.KeyBackspace, false)
	} else {
		d.UI.TextInput(value)
	}
}

func relationshipNumber(t *testing.T, d *Demo, id string) float64 {
	t.Helper()
	value, err := strconv.ParseFloat(studyWidget(t, d, id).Text, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		t.Fatalf("invalid numeric field %s: %q", id, studyWidget(t, d, id).Text)
	}
	return value
}

func TestDynamicLinkedDimensionsCaptureRatioAndPreserveEditor(t *testing.T) {
	d, _ := relationshipDemo(t, dynamicLinkedExample)
	studyActivate(t, d, "dynamic-linked-lock")
	width := studyWidget(t, d, "dynamic-linked-width")
	relationshipText(t, d, width.ID, "0960")
	if width.Text != "0960" || relationshipNumber(t, d, "dynamic-linked-height") != 540 {
		t.Fatal("width edit did not preserve its native text or update height")
	}
	anchor, caret, ok := d.UI.Selection(width.ID)
	if !ok || anchor != 4 || caret != 4 || d.UI.Focused() != width.ID {
		t.Fatal("linked update disturbed the active editor selection/focus", anchor, caret)
	}
	relationshipText(t, d, "dynamic-linked-height", "450")
	if relationshipNumber(t, d, width.ID) != 800 {
		t.Fatal("height edit did not update width")
	}
	studyActivate(t, d, "dynamic-linked-lock")
	relationshipText(t, d, width.ID, "900")
	if relationshipNumber(t, d, "dynamic-linked-height") != 450 {
		t.Fatal("unlocked edit changed the other dimension")
	}
	studyActivate(t, d, "dynamic-linked-lock")
	relationshipText(t, d, "dynamic-linked-height", "500")
	if relationshipNumber(t, d, width.ID) != 1000 {
		t.Fatal("relocking retained an old ratio instead of capturing 900:450")
	}
	retained, _ := d.UI.Lookup(width.ID)
	if retained != width || retained.Kind != fluidui.InputKind {
		t.Fatal("linking replaced the native input")
	}
}

func TestDynamicLinkedDimensionsRejectInvalidAndClampBothAxes(t *testing.T) {
	d, _ := relationshipDemo(t, dynamicLinkedExample)
	studyActivate(t, d, "dynamic-linked-lock")
	for _, value := range []string{"", "NaN", "+Inf", "-12", "0", "not a number"} {
		relationshipText(t, d, "dynamic-linked-width", value)
		if !studyWidget(t, d, "dynamic-linked-width").Invalid || relationshipNumber(t, d, "dynamic-linked-height") != 720 {
			t.Fatalf("invalid %q changed the valid paired dimension", value)
		}
	}
	relationshipText(t, d, "dynamic-linked-width", "1280")
	relationshipText(t, d, "dynamic-linked-height", "9000")
	if !studyWidget(t, d, "dynamic-linked-height").Invalid {
		t.Fatal("uncommitted out-of-range height lacks validation")
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	d.UI.KeyUp(fluidui.KeyEnter, false)
	if relationshipNumber(t, d, "dynamic-linked-width") != 8192 || relationshipNumber(t, d, "dynamic-linked-height") != 4608 {
		t.Fatal("clamping broke the captured ratio or exceeded the other axis")
	}
	relationshipText(t, d, "dynamic-linked-height", ".25")
	d.UI.KeyDown(fluidui.KeyEnter, false)
	d.UI.KeyUp(fluidui.KeyEnter, false)
	w, h := relationshipNumber(t, d, "dynamic-linked-width"), relationshipNumber(t, d, "dynamic-linked-height")
	if h != 1 || math.Abs(w/h-16.0/9) > 1e-12 || studyWidget(t, d, "dynamic-linked-height").Invalid {
		t.Fatal("lower bound lost ratio or validation state", w, h)
	}
}

func TestDynamicLinkedDimensionsCannotLockInvalidPair(t *testing.T) {
	d, _ := relationshipDemo(t, dynamicLinkedExample)
	relationshipText(t, d, "dynamic-linked-width", "invalid")
	studyActivate(t, d, "dynamic-linked-lock")
	if studyWidget(t, d, "dynamic-linked-lock").Checked || studyWidget(t, d, "dynamic-linked-width").Text != "invalid" || d.UI.Focused() != "dynamic-linked-width" {
		t.Fatal("locking discarded invalid text instead of requesting a correction")
	}
	relationshipText(t, d, "dynamic-linked-width", "960")
	studyActivate(t, d, "dynamic-linked-lock")
	if !studyWidget(t, d, "dynamic-linked-lock").Checked {
		t.Fatal("corrected dimensions could not be linked")
	}
}

func TestDynamicEditorSaveCancelAndFocus(t *testing.T) {
	d, _ := relationshipDemo(t, dynamicEditorExample)
	name := studyWidget(t, d, "dynamic-editor-name")
	initial := name.Bounds
	if err := d.UI.Focus(name.ID); err == nil {
		t.Fatal("viewing a record allowed editing without Edit")
	}
	studyActivate(t, d, "dynamic-editor-edit")
	if d.UI.Focused() != name.ID || name.Inert || !studyWidget(t, d, "dynamic-editor-details").Open {
		t.Fatal("Edit failed to activate/focus retained fields and reveal details")
	}
	if name.Bounds != initial {
		t.Fatal("editing moved the original record fields", initial, name.Bounds)
	}
	relationshipText(t, d, name.ID, "  Updated guidelines  ")
	relationshipText(t, d, "dynamic-editor-notes", "Approved for release")
	studyActivate(t, d, "dynamic-editor-save")
	if name.Text != "Updated guidelines" || !name.Inert || d.UI.Focused() != "dynamic-editor-edit" {
		t.Fatal("Save failed to commit normalised values and return focus")
	}
	studyActivate(t, d, "dynamic-editor-edit")
	relationshipText(t, d, name.ID, "Discard this title")
	relationshipText(t, d, "dynamic-editor-notes", "Discard these notes")
	studyActivate(t, d, "dynamic-editor-cancel")
	if name.Text != "Updated guidelines" || studyWidget(t, d, "dynamic-editor-notes").Text != "Approved for release" || d.UI.Focused() != "dynamic-editor-edit" {
		t.Fatal("Cancel failed to restore the saved record and focus")
	}
	if studyWidget(t, d, "dynamic-editor-details").Open || !studyWidget(t, d, "dynamic-editor-save").Hidden {
		t.Fatal("completed editor left editing actions available")
	}
	retained, _ := d.UI.Lookup(name.ID)
	if retained != name {
		t.Fatal("editor replaced the retained native field")
	}
}

func TestDynamicEditorInvalidSaveRetainsDraftAndFocus(t *testing.T) {
	d, _ := relationshipDemo(t, dynamicEditorExample)
	studyActivate(t, d, "dynamic-editor-edit")
	relationshipText(t, d, "dynamic-editor-name", "")
	studyActivate(t, d, "dynamic-editor-save")
	if d.UI.Focused() != "dynamic-editor-name" || !studyWidget(t, d, "dynamic-editor-name").Invalid || !studyWidget(t, d, "dynamic-editor-details").Open {
		t.Fatal("invalid save dismissed the draft instead of returning to its invalid field")
	}
	relationshipText(t, d, "dynamic-editor-name", "Corrected title")
	studyActivate(t, d, "dynamic-editor-save")
	if studyWidget(t, d, "dynamic-editor-name").Invalid || studyWidget(t, d, "dynamic-editor-name").Text != "Corrected title" {
		t.Fatal("corrected draft did not save")
	}
}

func TestDynamicRelationshipsReducedMotionAndRest(t *testing.T) {
	for _, test := range []struct {
		name, action string
		build        func(*Demo) dynamicExample
	}{{"linked", "dynamic-linked-lock", dynamicLinkedExample}, {"editor", "dynamic-editor-edit", dynamicEditorExample}} {
		t.Run(test.name, func(t *testing.T) {
			d, example := relationshipDemo(t, test.build)
			if example.pending() || example.tick(0) {
				t.Fatal("idle relationship requests frames")
			}
			studyActivate(t, d, test.action)
			if !example.pending() {
				t.Fatal("relationship transition was not scheduled")
			}
			example.tick(.04)
			d.UI.ReducedMotion = true
			if !example.tick(.05) || example.pending() || example.tick(.06) {
				t.Fatal("reduced motion did not snap an in-flight transition and become idle")
			}
		})
	}
	motion := newDynamicRelationshipMotion()
	motion.set(1, 0, false)
	for i := range 240 {
		motion.step(float64(i)/60, false)
	}
	if !motion.value.Settled() || motion.amount() != 1 || motion.step(5, false) {
		t.Fatal("relationship spring failed to settle")
	}
	motion.set(0, 5, true)
	if motion.amount() != 0 || !motion.value.Settled() {
		t.Fatal("reduced motion toggle did not update immediately")
	}
}

func TestDynamicRelationshipFieldsStayReachableAfterResize(t *testing.T) {
	for _, test := range []struct {
		name  string
		build func(*Demo) dynamicExample
		ids   []string
	}{
		{"linked", dynamicLinkedExample, []string{"dynamic-linked-width", "dynamic-linked-height", "dynamic-linked-lock"}},
		{"editor", dynamicEditorExample, []string{"dynamic-editor-name", "dynamic-editor-collection", "dynamic-editor-notes", "dynamic-editor-save", "dynamic-editor-cancel"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			d, example := relationshipDemo(t, test.build)
			d.UI.ReducedMotion = true
			if test.name == "editor" {
				studyActivate(t, d, "dynamic-editor-edit")
			}
			for _, width := range []float64{300, 600, 300} {
				if err := d.UI.Layout(fluidui.Rect{W: width, H: 340}); err != nil {
					t.Fatal(err)
				}
				outer, _ := d.UI.Bounds(example.element.Widget.ID)
				for _, id := range test.ids {
					b, _ := d.UI.Bounds(id)
					if b.W <= 0 || b.H <= 0 || b.X < outer.X || b.X+b.W > outer.X+outer.W+.1 || b.Y < outer.Y || b.Y+b.H > outer.Y+outer.H+.1 {
						t.Fatalf("%s escaped the %gpx section: field=%+v section=%+v", id, width, b, outer)
					}
					if err := d.UI.Focus(id); err != nil {
						t.Fatalf("%s became unreachable after resize: %v", id, err)
					}
				}
			}
		})
	}
}

func TestDynamicEditorSavedValuesRemainAccessible(t *testing.T) {
	d, _ := relationshipDemo(t, dynamicEditorExample)
	summary := func() fluidui.AccessibilityNode {
		t.Helper()
		for _, node := range d.UI.AccessibilityTree() {
			if node.WidgetID == "dynamic-editor-fields" {
				return node
			}
		}
		t.Fatal("saved record summary missing from accessibility tree")
		return fluidui.AccessibilityNode{}
	}
	if node := summary(); !strings.Contains(node.Description, "Brand guidelines") || !strings.Contains(node.Description, "Design system") || node.Actions != 0 {
		t.Fatal("saved values are not readable without a duplicate focus target", node)
	}
	studyActivate(t, d, "dynamic-editor-edit")
	if summary().Description != "" {
		t.Fatal("editing announces a stale saved-value summary")
	}
	relationshipText(t, d, "dynamic-editor-name", "Published guidelines")
	studyActivate(t, d, "dynamic-editor-save")
	if node := summary(); !strings.Contains(node.Description, "Published guidelines") || strings.Contains(node.Description, "Brand guidelines") {
		t.Fatal("save did not update readable record values", node)
	}
	studyActivate(t, d, "dynamic-editor-edit")
	relationshipText(t, d, "dynamic-editor-name", "Discarded draft")
	studyActivate(t, d, "dynamic-editor-cancel")
	if node := summary(); !strings.Contains(node.Description, "Published guidelines") || strings.Contains(node.Description, "Discarded draft") {
		t.Fatal("cancel did not restore saved record semantics", node)
	}
}
