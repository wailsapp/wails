package fluiduidemo

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image/color"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func studyWidget(t *testing.T, d *Demo, id string) *fluidui.Widget {
	t.Helper()
	w, ok := d.UI.Lookup(id)
	if !ok {
		t.Fatalf("missing widget %s", id)
	}
	return w
}

func studyActivate(t *testing.T, d *Demo, id string) {
	t.Helper()
	if err := d.UI.Focus(id); err != nil {
		t.Fatal(err)
	}
	key := fluidui.KeyEnter
	if studyWidget(t, d, id).Kind == fluidui.RadioKind {
		key = fluidui.KeySpace
	}
	d.UI.KeyDown(key, false)
	d.UI.KeyUp(key, false)
}

func TestStudyControlInteractions(t *testing.T) {
	d, err := NewStudy(false, "controls")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.UI.Layout(fluidui.Rect{W: 1440, H: 1000}); err != nil {
		t.Fatal(err)
	}
	labelBounds, _ := d.UI.Bounds("study-setting-notifications-label")
	d.UI.PointerDown(labelBounds.X+2, labelBounds.Y+2)
	d.UI.PointerUp(labelBounds.X+2, labelBounds.Y+2)
	if studyWidget(t, d, "study-switch-notifications").Checked {
		t.Fatal("switch caption did not activate its control")
	}
	if !studyWidget(t, d, "study-checkbox-all").Indeterminate {
		t.Fatal("partial selection was not represented as mixed")
	}
	studyActivate(t, d, "study-checkbox-all")
	if studyWidget(t, d, "study-checkbox-count").Text != "Showing 1,650 items · 4 of 4 selected" {
		t.Fatal("select all did not update the collection")
	}
	studyActivate(t, d, "study-checkbox-photos")
	if studyWidget(t, d, "study-checkbox-all").Checked || !studyWidget(t, d, "study-checkbox-all").Indeterminate || studyWidget(t, d, "study-checkbox-count").Text != "Showing 446 items · 3 of 4 selected" {
		t.Fatal("individual choice did not update aggregate")
	}
	studyActivate(t, d, "study-plan::team")
	studyActivate(t, d, "study-plan-continue")
	if d.message.Text != "Team plan selected" {
		t.Fatalf("plan action retained stale selection: %s", d.message.Text)
	}
	studyActivate(t, d, "study-control-tabs::tab:activity")
	if err := d.UI.Layout(fluidui.Rect{W: 1440, H: 1000}); err != nil {
		t.Fatal(err)
	}
	if value, err := d.UI.TabsValue("study-control-tabs"); err != nil || value != "activity" {
		t.Fatal("tabs did not change visible content")
	}
	if err := d.UI.Focus("study-control-tabs::tab:billing"); err == nil {
		t.Fatal("disabled billing tab accepted keyboard focus")
	}
	for range 4 {
		studyActivate(t, d, "study-upload-send")
	}
	if studyWidget(t, d, "study-upload-progress").Value != 1 || !studyWidget(t, d, "study-upload-send").Disabled {
		t.Fatal("upload did not reach its completed state")
	}
	studyActivate(t, d, "study-upload-reset")
	if studyWidget(t, d, "study-upload-progress").Value != 0 || !studyWidget(t, d, "study-upload-reset").Disabled {
		t.Fatal("reset did not restore upload state")
	}
	studyActivate(t, d, "study-disclosure-advanced::trigger")
	if err := d.UI.Layout(fluidui.Rect{W: 1440, H: 1000}); err != nil {
		t.Fatal(err)
	}
	studyActivate(t, d, "study-sync")
	studyActivate(t, d, "study-disclosure-advanced::trigger")
	studyActivate(t, d, "study-disclosure-advanced::trigger")
	if studyWidget(t, d, "study-sync").Checked {
		t.Fatal("disclosure lost its retained setting")
	}
	studyActivate(t, d, "study-action-dialog")
	if !studyWidget(t, d, "study-controls-dialog").Open {
		t.Fatal("dialog did not open")
	}
	footer, _ := d.UI.Bounds("study-dialog-footer")
	cancel, _ := d.UI.Bounds("study-dialog-cancel")
	save, _ := d.UI.Bounds("study-dialog-save")
	if cancel.X <= footer.X || save.X <= cancel.X || save.X+save.W > footer.X+footer.W+.1 {
		t.Fatalf("dialog actions are not grouped at the right: footer=%+v cancel=%+v save=%+v", footer, cancel, save)
	}
	studyActivate(t, d, "study-dialog-save")
	if studyWidget(t, d, "study-controls-dialog").Open {
		t.Fatal("dialog did not close")
	}
}

func TestStudyWorkspaceSelectionAndFiltering(t *testing.T) {
	d, err := NewStudy(true, "workspace")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.UI.Layout(fluidui.Rect{W: 1440, H: 1000}); err != nil {
		t.Fatal(err)
	}
	studyActivate(t, d, "study-stock-LUMO")
	if studyWidget(t, d, "study-stock-symbol").Text != "LUMO" || studyWidget(t, d, "study-stock-price").Text != "243.42" {
		t.Fatal("row selection did not update stock detail")
	}
	studyActivate(t, d, "study-buy")
	if !strings.Contains(studyWidget(t, d, "study-order-dialog").Text, "LUMO") {
		t.Fatal("order preview did not follow selected stock")
	}
	studyActivate(t, d, "study-order-done")
	if err := d.UI.SetTabsValue("study-stock-filter", "gainers"); err != nil {
		t.Fatal(err)
	}
	if !studyWidget(t, d, "study-stock-ORBX").Hidden || studyWidget(t, d, "study-stock-LUMO").Hidden {
		t.Fatal("gainers filter failed")
	}
	if err := d.UI.Focus("study-stock-search"); err != nil {
		t.Fatal(err)
	}
	d.UI.TextInput("halo")
	if studyWidget(t, d, "study-stock-HLRB").Hidden || !studyWidget(t, d, "study-stock-LUMO").Hidden || studyWidget(t, d, "study-stock-count").Text != "1 instrument" {
		t.Fatal("search did not combine with active filter")
	}
	before := studyWidget(t, d, "study-stock-chart").Chart.Series[0].Values[0]
	if err := d.UI.SetTabsValue("study-stock-period", "month"); err != nil {
		t.Fatal(err)
	}
	if studyWidget(t, d, "study-stock-chart").Chart.Series[0].Values[0] == before {
		t.Fatal("chart period did not update sample values")
	}
}

func TestStudyLayoutsKeepPanelsWithinViewport(t *testing.T) {
	for _, view := range []string{"workspace", "controls"} {
		d, err := NewStudy(false, view)
		if err != nil {
			t.Fatal(err)
		}
		for _, size := range []fluidui.Rect{{W: 1440, H: 1000}, {W: 680, H: 520}, {W: 1440, H: 1000}} {
			if err := d.UI.Layout(size); err != nil {
				t.Fatal(err)
			}
			ids := []string{"study-sidebar", "study-main", "study-header"}
			if view == "controls" {
				ids = append(ids, "study-switches", "study-checkboxes", "study-editors", "study-specialized")
			} else {
				ids = append(ids, "study-watchlist", "study-stock-detail")
			}
			for _, id := range ids {
				b, ok := d.UI.Bounds(id)
				if !ok || b.W <= 0 || b.H <= 0 || b.X < 0 || b.X+b.W > size.W+.1 {
					t.Fatalf("%s/%s outside width %.0f: %+v", view, id, size.W, b)
				}
			}
		}
		d.Close()
	}
	if _, err := NewStudy(false, "missing"); err == nil {
		t.Fatal("unknown study accepted")
	}
}

func TestStudyRangesFollowDisplayedQuote(t *testing.T) {
	d, err := NewStudy(false, "workspace")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.UI.Layout(fluidui.Rect{W: 1440, H: 1000}); err != nil {
		t.Fatal(err)
	}
	for _, symbol := range []string{"ORBX", "LUMO", "KLPW"} {
		studyActivate(t, d, "study-stock-"+symbol)
		price, err := strconv.ParseFloat(studyWidget(t, d, "study-stock-price").Text, 64)
		if err != nil {
			t.Fatal(err)
		}
		for i := range 3 {
			var low, high float64
			if _, err := fmt.Sscanf(studyWidget(t, d, fmt.Sprintf("study-range-caption-%d", i)).Text, "%f — %f", &low, &high); err != nil {
				t.Fatal(err)
			}
			fraction := studyWidget(t, d, fmt.Sprintf("study-range-value-%d", i)).Value
			if high <= low || price < low || price > high || math.Abs((low+fraction*(high-low))-price) > 1e-8 {
				t.Fatalf("%s range %d bar does not locate displayed quote: price=%v low=%v high=%v fraction=%v", symbol, i, price, low, high, fraction)
			}
		}
	}
}

// Capture the text painter's effective opacity without depending on a font rasterizer.
type studyTextBackend struct {
	uihost.Backend[fluidui.Rect]
	opacity, textOpacity float64
}

func (*studyTextBackend) Close() {}
func (*studyTextBackend) Measure(text string, size float64, _ int) (float64, float64) {
	return float64(len(text)) * size / 2, size
}
func (b *studyTextBackend) Text(_ fluidui.Rect, _ string, _ float64, _ int, _ color.Color, _ bool, _ float64) {
	b.textOpacity = b.opacity
}
func (b *studyTextBackend) Opacity(value float64, draw func()) {
	previous := b.opacity
	b.opacity *= value
	draw()
	b.opacity = previous
}

func TestStudyTextUsesInheritedDisabledState(t *testing.T) {
	for _, theme := range []fluidui.Theme{borealis.Light(), borealis.Dark()} {
		backend := &studyTextBackend{opacity: 1}
		r, err := fluidui.NewGPURenderer(uihost.Key{}, 300, 50, 1, theme, backend)
		if err != nil {
			t.Fatal(err)
		}
		caption := studioText("caption", "Managed by your organisation", 12, 400, true)
		caption.Widget.Bounds = fluidui.Rect{W: 300, H: 24}
		caption.Widget.PaintControl(r, caption.Widget, fluidui.ControlState{})
		if backend.textOpacity != 1 {
			t.Fatal("enabled caption was dimmed")
		}
		// The widget itself remains enabled: its parent supplies the effective state.
		caption.Widget.PaintControl(r, caption.Widget, fluidui.ControlState{State: fluidui.State{Disabled: true}})
		if backend.textOpacity <= 0 || backend.textOpacity >= .6 {
			t.Fatalf("caption ignored inherited disabled state: opacity=%v", backend.textOpacity)
		}
		progress := .5
		for _, disabled := range []bool{true, false} {
			caption.Widget.PaintControl(r, caption.Widget, fluidui.ControlState{State: fluidui.State{Disabled: disabled, DisabledProgress: &progress}})
			if backend.textOpacity <= .45 || backend.textOpacity >= 1 {
				t.Fatalf("caption snapped during disabled=%v transition: opacity=%v", disabled, backend.textOpacity)
			}
		}
		r.Close()
	}
}
