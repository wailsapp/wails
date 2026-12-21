package borealis

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func TestSelectContentPreservesChoiceIconsAndClipping(t *testing.T) {
	for name, theme := range map[string]fluidui.Theme{"light": Light(), "dark": Dark()} {
		for _, width := range []float64{20, 100, 240} {
			for _, override := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/width-%g/override-%t", name, width, override), func(t *testing.T) {
					checkSelectContent(t, theme, width, override)
				})
			}
		}
	}
}

func checkSelectContent(t *testing.T, theme fluidui.Theme, width float64, override bool) {
	t.Helper()
	e := fluidui.NewSelect(fluidui.SelectProps{Value: "a", Options: []fluidui.SelectOption{{Value: "a", Label: "Café 日本語 workspace", Icons: fluidui.IconSlots{Leading: lucide.Folder}}}}).ID("choice")
	e.Widget.Bounds = fluidui.Rect{X: 10, Y: 20, W: width, H: 32}
	glyph := lucide.Folder
	if override {
		e.Widget.Icons = fluidui.IconSlots{Leading: lucide.Search}
		glyph = lucide.Search
	}
	g := paintActionContent(t, theme, e, fluidui.ControlState{State: fluidui.State{Disabled: true}})
	content := fluidui.Rect{X: 22, Y: 20, W: max(0, width-40), H: 32}
	if content.W == 0 {
		if len(g.icons) != 0 || len(g.labels) != 0 {
			t.Fatal("no label room must not draw unclipped content")
		}
		return
	}
	if len(g.labels) != 1 || len(g.icons) != 1 || g.icons[0].glyph != glyph || g.icons[0].clip != content || g.icons[0].opacity != .45 {
		t.Fatalf("choice content lost its label, icon, clipping or disabled state: icons=%+v labels=%+v", g.icons, g.labels)
	}
	for _, label := range g.labels {
		if !utf8.ValidString(label.text) || label.bounds.X < content.X || label.bounds.X+label.bounds.W > content.X+content.W || label.opacity != .45 {
			t.Fatalf("choice content escaped: %+v", label)
		}
		if width == 100 && !strings.HasSuffix(label.text, "…") {
			t.Fatalf("narrow choice was not ellipsized: %q", label.text)
		}
	}
}

func TestSkinTabsFitTrack(t *testing.T) {
	if got := Metrics.TabHeight + 6; got != Metrics.TabListHeight {
		t.Fatalf("tab and track padding occupy %vpx, want %v", got, Metrics.TabListHeight)
	}
}

func TestMixedCheckboxUsesDashAndSelectedColor(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		for _, checked := range []bool{false, true} {
			e := fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: checked, Indeterminate: true}).ID("mixed")
			e.Widget.Bounds = fluidui.Rect{X: 10, Y: 20, W: 16, H: 16}
			g := paintActionContent(t, theme, e, fluidui.ControlState{State: fluidui.State{Checked: checked, Indeterminate: true, Disabled: true}})
			if len(g.fills) != 2 || g.fills[0].ink != theme.Primary || g.fills[0].opacity != .45 {
				t.Fatalf("mixed checkbox lost selected fill or disabled state: %+v", g.fills)
			}
			if g.fills[1].bounds != (fluidui.Rect{X: 14, Y: 27, W: 8, H: 2}) || g.fills[1].ink != theme.PrimaryForeground || g.polygons != 0 {
				t.Fatalf("mixed checkbox must display the dash even when checked: fills=%+v polygons=%d", g.fills, g.polygons)
			}
		}
	}
}

func TestRadioKeyboardAndDisabledLabel(t *testing.T) {
	view := fluidui.NewUI()
	view.SetSkin(Skin())
	var selected string
	e := fluidui.NewRadioGroup(fluidui.RadioGroupProps{Value: "one", Options: []fluidui.Choice{{Value: "one", Text: "First"}, {Value: "skip", Text: "Unavailable", Disabled: true}, {Value: "two", Text: "Second"}}, OnChange: func(value string) { selected = value }}).ID("mode")
	if err := view.AddTree(e); err != nil {
		t.Fatal(err)
	}
	if err := view.Focus("mode::one"); err != nil {
		t.Fatal(err)
	}
	view.KeyDown(fluidui.KeyDown, false)
	if selected != "two" {
		t.Fatalf("radio navigation selected %q, want second enabled choice", selected)
	}
	if view.FocusWidget("mode::skip") {
		t.Fatal("disabled choice received focus")
	}
}
