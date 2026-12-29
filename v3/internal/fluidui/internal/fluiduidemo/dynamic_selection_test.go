package fluiduidemo

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func selectionFixture(t *testing.T) (*Demo, dynamicExample) {
	t.Helper()
	d := &Demo{UI: fluidui.NewUI(), dynamicLights: true}
	d.UI.SetSkin(borealis.Skin())
	example := dynamicSelectionExample(d)
	if err := d.UI.AddTree(fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column}, example.element).ID("selection-fixture")); err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 1000, H: 800}); err != nil {
		t.Fatal(err)
	}
	return d, example
}

func selectionDraft(t *testing.T, d *Demo, field, value string) {
	t.Helper()
	if err := d.UI.Focus(field); err != nil {
		t.Fatal(err)
	}
	if err := d.UI.KeyDownWithModifiers(fluidui.KeyA, fluidui.Modifiers{Control: true}); err != nil {
		t.Fatal(err)
	}
	d.UI.TextInput(value)
}

func selectionValues(t *testing.T, d *Demo, want ...string) {
	t.Helper()
	for i, text := range want {
		if got := studyWidget(t, d, fmt.Sprintf("dynamic-selection-%d-value", i)).Text; got != text {
			t.Fatalf("layer %d: got %q, want %q", i, got, text)
		}
	}
}

func TestDynamicSelectionKeyboardPresetsAndStableRows(t *testing.T) {
	d, example := selectionFixture(t)
	if got := studyWidget(t, d, "dynamic-selection-summary").Text; got != "Mixed · 40–90%" {
		t.Fatal(got)
	}
	before := []fluidui.Rect{}
	for i := range 5 {
		b, _ := d.UI.Bounds(fmt.Sprintf("dynamic-selection-%d-row", i))
		before = append(before, b)
	}
	if err := d.UI.Focus("dynamic-selection-2-check"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeySpace, false)
	if studyWidget(t, d, "dynamic-selection-2-check").Checked || d.UI.Focused() != "dynamic-selection-2-check" {
		t.Fatal("checkbox selection lost native state or focus")
	}
	if !example.pending() || !example.tick(.05) {
		t.Fatal("selection change did not animate")
	}
	for _, preset := range []struct {
		id      string
		checked []bool
	}{{"single", []bool{false, false, true, false, false}}, {"adjacent", []bool{false, true, true, true, false}}, {"separate", []bool{true, false, true, false, true}}} {
		studyActivate(t, d, "dynamic-selection-"+preset.id)
		for i, want := range preset.checked {
			if studyWidget(t, d, fmt.Sprintf("dynamic-selection-%d-check", i)).Checked != want {
				t.Fatalf("%s: wrong selection for row %d", preset.id, i)
			}
		}
		if err := d.UI.Layout(fluidui.Rect{W: 1000, H: 800}); err != nil {
			t.Fatal(err)
		}
		for i, original := range before {
			b, _ := d.UI.Bounds(fmt.Sprintf("dynamic-selection-%d-row", i))
			if b != original {
				t.Fatalf("selection moved row %d: %+v -> %+v", i, original, b)
			}
		}
	}
	// The attached text label remains a pointer target for its native checkbox.
	b, _ := d.UI.Bounds("dynamic-selection-1-name")
	d.UI.PointerDown(b.X+3, b.Y+b.H/2)
	d.UI.PointerUp(b.X+3, b.Y+b.H/2)
	if !studyWidget(t, d, "dynamic-selection-1-check").Checked {
		t.Fatal("row label did not activate its checkbox")
	}
}

func TestDynamicSelectionReplacementAndOffsetClamping(t *testing.T) {
	d, _ := selectionFixture(t)
	selectionDraft(t, d, "dynamic-selection-adjust-value::input", "50")
	studyActivate(t, d, "dynamic-selection-adjust-together")
	selectionValues(t, d, "25%", "50%", "80%", "100%", "50%")
	if !strings.Contains(studyWidget(t, d, "dynamic-selection-result").Text, "+10 points") {
		t.Fatal("bounded adjustment did not report the actual common delta")
	}
	selectionDraft(t, d, "dynamic-selection-adjust-value::input", "-200")
	studyActivate(t, d, "dynamic-selection-adjust-together")
	selectionValues(t, d, "25%", "0%", "30%", "50%", "50%")
	selectionDraft(t, d, "dynamic-selection-set-value::input", "72.5")
	studyActivate(t, d, "dynamic-selection-set-all")
	selectionValues(t, d, "25%", "72.5%", "72.5%", "72.5%", "50%")
	if got := studyWidget(t, d, "dynamic-selection-summary").Text; got != "Shared · 72.5%" {
		t.Fatal(got)
	}
	selectionDraft(t, d, "dynamic-selection-set-value::input", "invalid")
	studyActivate(t, d, "dynamic-selection-set-all")
	selectionValues(t, d, "25%", "72.5%", "72.5%", "72.5%", "50%")
	if !studyWidget(t, d, "dynamic-selection-set-value::input").Invalid {
		t.Fatal("invalid replacement was not exposed by the number editor")
	}
	selectionDraft(t, d, "dynamic-selection-set-value::input", "180")
	studyActivate(t, d, "dynamic-selection-set-all")
	selectionValues(t, d, "25%", "100%", "100%", "100%", "50%")
	if studyWidget(t, d, "dynamic-selection-set-value::input").Text != "100" {
		t.Fatal("replacement was not normalised by the number editor")
	}
}

func TestDynamicSelectionEmptyAndReducedMotion(t *testing.T) {
	d, example := selectionFixture(t)
	d.UI.AnimationTime = 100
	studyActivate(t, d, "dynamic-selection-separate")
	if !example.tick(100.05) || !example.pending() {
		t.Fatal("spring jumped to its target after the host was idle")
	}
	d.UI.ReducedMotion = true
	if !example.tick(100.06) || example.pending() {
		t.Fatal("reduced motion did not settle an in-flight transition")
	}
	for _, i := range []int{0, 2, 4} {
		studyActivate(t, d, fmt.Sprintf("dynamic-selection-%d-check", i))
	}
	if example.pending() {
		t.Fatal("reduced-motion selection started another spring")
	}
	if got := studyWidget(t, d, "dynamic-selection-summary").Text; got != "No layers selected" {
		t.Fatal(got)
	}
	for _, id := range []string{"set-all", "adjust-together", "set-value::input", "adjust-value::input"} {
		if err := d.UI.Focus("dynamic-selection-" + id); err == nil {
			t.Fatalf("empty-selection action %s still accepts focus", id)
		}
	}
	selectionValues(t, d, "25%", "40%", "70%", "90%", "50%")
}

func TestDynamicSelectionRapidRetargetKeepsDisplayedPosition(t *testing.T) {
	d := &Demo{UI: fluidui.NewUI()}
	s := &dynamicSelection{demo: d, replacement: 60, adjustment: 10, values: []float64{25, 40, 70, 90, 50}}
	if err := d.UI.AddTree(s.build()); err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 1000, H: 800}); err != nil {
		t.Fatal(err)
	}
	d.UI.AnimationTime = 10
	studyActivate(t, d, "dynamic-selection-single")
	s.tick(10.04)
	if value := s.motions[1].Value().Get(); value <= 0 || value >= 1 {
		t.Fatal("selection skipped its intermediate appearance", value)
	}
	for i, preset := range []string{"adjacent", "separate", "single"} {
		now := 10.04 + float64(i)*.04
		s.tick(now)
		before := make([]float64, len(s.motions))
		for i, motion := range s.motions {
			before[i] = motion.Value().Get()
		}
		d.UI.AnimationTime = now
		studyActivate(t, d, "dynamic-selection-"+preset)
		s.tick(now)
		for i, motion := range s.motions {
			if math.Abs(motion.Value().Get()-before[i]) > 1e-9 {
				t.Fatalf("%s jumped at retarget: %g -> %g", preset, before[i], motion.Value().Get())
			}
		}
	}
	d.UI.ReducedMotion = true
	s.tick(10.13)
	if s.pending() {
		t.Fatal("turning animations off left selection moving")
	}
	for i, motion := range s.motions {
		if motion.Value().Get() != s.motionTarget(i) {
			t.Fatal("turning animations off did not present the latest selection")
		}
	}
}

func TestDynamicSelectionAccessibleActionsCommitFocusedDraft(t *testing.T) {
	d, _ := selectionFixture(t)
	activate := func(id string) {
		t.Helper()
		for _, node := range d.UI.AccessibilityTree() {
			if node.WidgetID == id {
				if !d.UI.PerformAccessibilityAction(node.ID, fluidui.AccessibilityActivate) {
					t.Fatal("accessibility activation failed", id)
				}
				return
			}
		}
		t.Fatal("action absent from accessibility tree", id)
	}
	selectionDraft(t, d, "dynamic-selection-set-value::input", "75")
	activate("dynamic-selection-set-all")
	selectionValues(t, d, "25%", "75%", "75%", "75%", "50%")
	if d.UI.Focused() != "dynamic-selection-set-value::input" {
		t.Fatal("accessible apply unexpectedly moved input focus")
	}
	selectionDraft(t, d, "dynamic-selection-adjust-value::input", "-20")
	activate("dynamic-selection-adjust-together")
	selectionValues(t, d, "25%", "55%", "55%", "55%", "50%")
	selectionDraft(t, d, "dynamic-selection-set-value::input", "invalid")
	activate("dynamic-selection-set-all")
	selectionValues(t, d, "25%", "55%", "55%", "55%", "50%")
}

func TestDynamicSelectionWrapsWithoutClipping(t *testing.T) {
	d, _ := selectionFixture(t)
	for _, width := range []float64{1000, 320, 760} {
		if err := d.UI.Layout(fluidui.Rect{W: width, H: 1000}); err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{"layers", "inspector", "set-row", "adjust-row"} {
			b, _ := d.UI.Bounds("dynamic-selection-" + id)
			if b.X < 0 || b.X+b.W > width+.1 {
				t.Fatalf("width %g: %s escapes viewport: %+v", width, id, b)
			}
		}
		left, _ := d.UI.Bounds("dynamic-selection-layers")
		right, _ := d.UI.Bounds("dynamic-selection-inspector")
		if width == 320 && right.Y < left.Y+left.H {
			t.Fatal("narrow inspector did not wrap below the layers")
		}
		if width == 1000 && right.Y != left.Y {
			t.Fatal("wide inspector did not share the list's baseline")
		}
	}
}

type selectionPaintBackend struct {
	uihost.Backend[fluidui.Rect]
	fills []fluidui.Rect
	clip  fluidui.Rect
}

func (*selectionPaintBackend) Close() {}
func (b *selectionPaintBackend) Fill(bounds fluidui.Rect, _ float64, _ color.Color) {
	b.fills = append(b.fills, bounds)
}
func (*selectionPaintBackend) Border(fluidui.Rect, float64, float64, color.Color) {}
func (b *selectionPaintBackend) Clip(bounds fluidui.Rect, _ float64, draw func()) {
	b.clip = bounds
	draw()
}
func (*selectionPaintBackend) Opacity(_ float64, draw func()) { draw() }

func TestDynamicSelectionSurfaceJoinsOnlyAdjacentRows(t *testing.T) {
	d, _ := selectionFixture(t)
	d.dynamicLights = false
	d.UI.ReducedMotion = true
	backend := &selectionPaintBackend{}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 1000, 800, 1, borealis.Light(), backend)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	paint := func(index int) (fluidui.Rect, bool) {
		t.Helper()
		backend.fills = nil
		row := studyWidget(t, d, fmt.Sprintf("dynamic-selection-%d-row", index))
		row.Paint(r, row.Bounds)
		if len(backend.fills) == 0 {
			return fluidui.Rect{}, false
		}
		if len(backend.fills) != 1 || backend.clip != row.Bounds {
			t.Fatal("selection decoration escaped its row clip")
		}
		return backend.fills[0], true
	}
	// The first/last rounded ends remain inside the outer rows, while joined
	// inner ends extend beyond their row clips so no internal border is drawn.
	for i := 1; i <= 3; i++ {
		b := studyWidget(t, d, fmt.Sprintf("dynamic-selection-%d-row", i)).Bounds
		shape, ok := paint(i)
		if !ok || (i > 1 && shape.Y >= b.Y) || (i < 3 && shape.Y+shape.H <= b.Y+b.H) {
			t.Fatalf("adjacent row %d has an unjoined edge: %+v / %+v", i, shape, b)
		}
	}
	studyActivate(t, d, "dynamic-selection-separate")
	for i := range 5 {
		b := studyWidget(t, d, fmt.Sprintf("dynamic-selection-%d-row", i)).Bounds
		shape, ok := paint(i)
		if ok != (i%2 == 0) || ok && (shape.Y <= b.Y || shape.Y+shape.H >= b.Y+b.H) {
			t.Fatalf("separate selection bridged an unselected row: %d %+v", i, shape)
		}
	}
}
