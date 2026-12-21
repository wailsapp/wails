package borealis

import (
	"image/color"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

type actionContentCall struct {
	bounds, clip fluidui.Rect
	glyph        lucide.Icon
	text         string
	ink          color.NRGBA
	opacity      float64
}

// This backend records geometry/state only. Live GPU captures verify pixels.
type actionContentGPU struct {
	uihost.Backend[fluidui.Rect]
	icons, labels    []actionContentCall
	fills, borders   []actionContentCall
	clip             fluidui.Rect
	opacity          float64
	polygons         int
	polygonOpacities []float64
}

func (*actionContentGPU) Close() {}
func (g *actionContentGPU) Fill(b fluidui.Rect, _ float64, ink color.Color) {
	g.fills = append(g.fills, g.paintCall(b, ink))
}
func (g *actionContentGPU) Border(b fluidui.Rect, _ float64, _ float64, ink color.Color) {
	g.borders = append(g.borders, g.paintCall(b, ink))
}
func (g *actionContentGPU) paintCall(b fluidui.Rect, ink color.Color) actionContentCall {
	return actionContentCall{bounds: b, ink: color.NRGBAModel.Convert(ink).(color.NRGBA), opacity: g.opacity}
}
func (*actionContentGPU) Shadow(fluidui.Rect, float64, float64, color.Color) {}
func (g *actionContentGPU) Polygon([][2]float64, color.Color) {
	g.polygons++
	g.polygonOpacities = append(g.polygonOpacities, g.opacity)
}
func (g *actionContentGPU) Clip(b fluidui.Rect, _ float64, draw func()) {
	previous := g.clip
	g.clip = b
	draw()
	g.clip = previous
}
func (g *actionContentGPU) Opacity(opacity float64, draw func()) {
	previous := g.opacity
	g.opacity *= opacity
	draw()
	g.opacity = previous
}
func (*actionContentGPU) Measure(text string, size float64, _ int) (float64, float64) {
	return float64(utf8.RuneCountInString(text)) * size / 2, size
}
func (g *actionContentGPU) Text(b fluidui.Rect, text string, _ float64, _ int, ink color.Color, _ bool, _ float64) {
	if text != "" {
		g.labels = append(g.labels, actionContentCall{bounds: b, clip: g.clip, text: text, ink: color.NRGBAModel.Convert(ink).(color.NRGBA), opacity: g.opacity})
	}
}
func (g *actionContentGPU) DrawIcon(b fluidui.Rect, icon lucide.Icon, _ float64, ink color.NRGBA) {
	g.icons = append(g.icons, actionContentCall{bounds: b, clip: g.clip, glyph: icon, ink: ink, opacity: g.opacity})
}

func paintActionContent(t *testing.T, theme fluidui.Theme, element fluidui.Element, state fluidui.ControlState) *actionContentGPU {
	t.Helper()
	gpu := &actionContentGPU{opacity: 1}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 300, 100, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	paint := Skin().PaintControl
	if element.Widget.PaintControl != nil {
		paint = element.Widget.PaintControl
	}
	if !paint(r, element.Widget, state) {
		t.Fatal("action painter did not claim the control")
	}
	return gpu
}

func TestActionContentPreservesIconSlotsAndState(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		for _, variant := range []fluidui.Variant{fluidui.Default, fluidui.Secondary, fluidui.Outline, fluidui.Destructive, fluidui.Ghost} {
			for _, kind := range []fluidui.Kind{fluidui.ButtonKind, fluidui.ToggleKind, fluidui.DropdownKind, fluidui.TabKind} {
				button := fluidui.NewButton("Save", fluidui.ButtonProps{Variant: variant, Icons: fluidui.IconSlots{Leading: lucide.Save, Trailing: lucide.ChevronDown}}).ID("action")
				button.Widget.Kind = kind
				button.Widget.Bounds = fluidui.Rect{X: 10, Y: 20, W: 160, H: 32}
				gpu := paintActionContent(t, theme, button, fluidui.ControlState{State: fluidui.State{Disabled: true, Checked: kind == fluidui.TabKind}})
				if len(gpu.icons) != 2 || len(gpu.labels) != 1 {
					t.Fatalf("%s/%s: icons=%d labels=%d", kind, variant, len(gpu.icons), len(gpu.labels))
				}
				_, ink, _ := ActionColors(theme, button.Widget, kind == fluidui.TabKind)
				for _, call := range append(gpu.icons, gpu.labels...) {
					if call.ink != ink || call.opacity != .45 {
						t.Fatalf("%s/%s: content lost disabled opacity or foreground: %+v", kind, variant, call)
					}
				}
				leading, trailing, label := gpu.icons[0], gpu.icons[1], gpu.labels[0]
				if leading.glyph != lucide.Save || trailing.glyph != lucide.ChevronDown || leading.bounds.Y != 28 || leading.bounds.W != 16 {
					t.Fatalf("icon identity or geometry changed: %+v", gpu.icons)
				}
				if label.bounds.X != leading.bounds.X+24 || trailing.bounds.X != label.bounds.X+label.bounds.W+8 || (leading.bounds.X+trailing.bounds.X+16)/2 != 90 {
					t.Fatalf("icons and label are not centred together with gaps: %+v %+v", gpu.icons, label)
				}
			}
		}
	}
}

func TestActionContentClipsAndEllipsizesNarrowLabels(t *testing.T) {
	for _, size := range []struct{ width, padding float64 }{{10, 0}, {32, 8}, {100, 8}} {
		width := size.width
		for _, icons := range []fluidui.IconSlots{{}, {Leading: lucide.Save, Trailing: lucide.ArrowRight}} {
			button := fluidui.NewButton("Save 日本語 changes", fluidui.ButtonProps{Icons: icons}).ID("action")
			button.Widget.Bounds = fluidui.Rect{X: 10, Y: 20, W: width, H: 32}
			gpu := paintActionContent(t, Light(), button, fluidui.ControlState{})
			content := fluidui.Rect{X: 10 + size.padding, Y: 20, W: width - 2*size.padding, H: 32}
			for _, icon := range gpu.icons {
				if icon.clip != content {
					t.Fatalf("icon escaped content clipping: %+v", icon)
				}
			}
			for _, label := range gpu.labels {
				if !utf8.ValidString(label.text) || !strings.HasSuffix(label.text, "…") || label.bounds.X < content.X || label.bounds.X+label.bounds.W > content.X+content.W {
					t.Fatalf("label escaped or failed to ellipsize: %+v within %+v", label, content)
				}
			}
		}
	}
}

func TestCompactActionKeepsSymbolAndIconRoom(t *testing.T) {
	for _, label := range []string{"+", "−", ""} {
		e := fluidui.NewButton(label, fluidui.ButtonProps{Variant: fluidui.Ghost}).ID("step")
		e.Widget.Bounds = fluidui.Rect{W: 24, H: 24}
		if label == "" {
			e.Widget.Icons.Leading = lucide.Plus
		}
		g := paintActionContent(t, Light(), e, fluidui.ControlState{})
		if label == "" {
			if len(g.icons) != 1 || g.icons[0].bounds.X != 4 || g.icons[0].clip.W != 16 {
				t.Fatalf("compact icon is clipped: %+v", g.icons)
			}
		} else if len(g.labels) != 1 || g.labels[0].text != label || g.labels[0].bounds.W < 16 {
			t.Fatalf("compact step symbol lost its content room: %+v", g.labels)
		}
	}
}

func TestActionContentIconOnlyAndExplicitColor(t *testing.T) {
	ink := fluidui.RGB(0x72a9d3)
	button := fluidui.NewButton("", fluidui.ButtonProps{Icons: fluidui.IconSlots{Trailing: lucide.Play, Options: fluidui.IconOptions{Color: ink}}}).ID("action")
	button.Widget.Bounds = fluidui.Rect{X: 10, Y: 20, W: 32, H: 32}
	gpu := paintActionContent(t, Dark(), button, fluidui.ControlState{})
	if len(gpu.icons) != 1 || len(gpu.labels) != 0 || gpu.icons[0].bounds != (fluidui.Rect{X: 18, Y: 28, W: 16, H: 16}) || gpu.icons[0].ink != ink {
		t.Fatalf("icon-only button lost its centred symbol or explicit colour: %+v", gpu)
	}
}

func TestBuiltInIconActionsDoNotAlsoDrawTypedSlots(t *testing.T) {
	for _, element := range []fluidui.Element{
		fluidui.NewButton("Add", fluidui.ButtonProps{Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true}).ID("button"),
		fluidui.NewToggle("Search", fluidui.ToggleProps{Icons: fluidui.IconSlots{Leading: lucide.Search}, IconOnly: true}).ID("toggle"),
	} {
		element.Widget.Bounds = fluidui.Rect{W: 32, H: 32}
		gpu := paintActionContent(t, Light(), element, fluidui.ControlState{})
		if len(gpu.icons) != 1 || gpu.icons[0].glyph == lucide.Save || len(gpu.labels) != 0 {
			t.Fatalf("an icon button draws its own icon, not the typed slots or its label: %+v", gpu)
		}
	}
}

func TestActionPaddingChangesContentGeometry(t *testing.T) {
	button := fluidui.NewButton("Apply", fluidui.ButtonProps{}).ID("padded").WithFlex(fluidui.FlexStyle{Padding: fluidui.Edges{Left: 40, Right: 10, Top: 12, Bottom: 4}})
	button.Widget.Bounds = fluidui.Rect{W: 200, H: 60}
	gpu := paintActionContent(t, Light(), button, fluidui.ControlState{})
	if len(gpu.labels) != 1 {
		t.Fatal("missing label")
	}
	label := gpu.labels[0].bounds
	if label.X < 40 || label.X+label.W > 190 || label.Y < 12 || label.Y+label.H > 56 {
		t.Fatal("label ignored explicit padding", label)
	}
}
