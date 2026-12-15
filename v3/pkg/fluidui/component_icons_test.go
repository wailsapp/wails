package fluidui

import (
	"image/color"
	"math"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

type componentIconCall struct {
	bounds  Rect
	glyph   lucide.Icon
	ink     color.NRGBA
	opacity float64
}
type componentTextCall struct {
	bounds  Rect
	text    string
	ink     color.NRGBA
	opacity float64
	size    float64
}
type componentIconGPU struct {
	*recordingGPU
	icons  []componentIconCall
	labels []componentTextCall
}

func (g *componentIconGPU) DrawIcon(b Rect, glyph lucide.Icon, _ float64, ink color.NRGBA) {
	g.icons = append(g.icons, componentIconCall{b, glyph, ink, g.opacity})
}
func (g *componentIconGPU) Text(b Rect, label string, size float64, _ int, ink color.Color, _ bool, _ float64) {
	g.texts++
	g.labels = append(g.labels, componentTextCall{b, label, color.NRGBAModel.Convert(ink).(color.NRGBA), g.opacity, size})
}
func componentRenderer(t *testing.T, theme Theme) (*Renderer, *componentIconGPU) {
	t.Helper()
	r, base := gpuRoutingRenderer(t, 772, 636, 1, theme)
	gpu := &componentIconGPU{recordingGPU: base}
	r.gpu = gpu
	return r, gpu
}

func TestComponentIconLayoutAndState(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		r, g := componentRenderer(t, theme)
		slots := IconSlots{Leading: lucide.Download, Trailing: lucide.ArrowRight}
		for _, v := range []Variant{Default, Outline, Secondary, Destructive, Ghost, Link} {
			g.icons, g.labels = nil, nil
			r.ButtonWithIcons(Rect{10, 20, 160, 36}, "Save", v, State{Disabled: true}, slots)
			if len(g.icons) != 2 || len(g.labels) != 1 {
				t.Fatalf("%s: icon/text count", v)
			}
			_, ink := r.variant(v, State{Disabled: true})
			for _, i := range g.icons {
				if i.opacity != .5 || i.ink != ink || i.bounds.W != 16 || i.bounds.Y != 30 {
					t.Fatalf("%s: icon state %+v", v, i)
				}
			}
			a, z, l := g.icons[0].bounds, g.icons[1].bounds, g.labels[0]
			if l.opacity != .5 || l.ink != ink || l.bounds.X != a.X+24 || z.X != l.bounds.X+l.bounds.W+8 || (a.X+z.X+16)/2 != 90 {
				t.Fatalf("%s: content not centered or spaced together: %+v %+v", v, g.icons, g.labels)
			}
		}
		g.icons, g.labels = nil, nil
		r.ButtonWithIcons(Rect{W: 70, H: 36}, "A very long title", Outline, State{}, slots)
		if g.labels[0].bounds.W != 22 || g.icons[1].bounds.X != 54 {
			t.Fatalf("long label overlaps end icon: %+v %+v", g.icons, g.labels)
		}
		if !strings.HasSuffix(g.labels[0].text, "…") {
			t.Fatal("long label clipped without an ellipsis", g.labels[0].text)
		}
		g.icons = nil
		r.ButtonWithIcons(Rect{W: 36, H: 36}, "", Outline, State{}, IconSlots{Trailing: lucide.Play})
		if g.icons[0].bounds != (Rect{10, 10, 16, 16}) {
			t.Fatal("icon-only centering")
		}
	}
}

func TestComponentIconEllipsisPreservesUnicodeAndFits(t *testing.T) {
	r, _ := componentRenderer(t, NeutralLight())
	for _, width := range []float64{0, 4, 20, 45} {
		text := r.ellipsize("Café 日本 🦊 controls", 12, 500, width)
		measured, _ := r.Measure(text, 12, 500)
		if !utf8.ValidString(text) || measured > width {
			t.Fatalf("invalid ellipsis %q: width %v > %v", text, measured, width)
		}
	}
}

func TestComponentIconWidgetRoutingAndSizes(t *testing.T) {
	r, g := componentRenderer(t, NeutralDark())
	ui := NewUI()
	for _, c := range []struct {
		kind Kind
		size float64
	}{
		{ButtonKind, 16}, {DropdownKind, 16}, {PaginationKind, 16}, {ToggleKind, 16}, {ToggleGroupKind, 16}, {TabKind, 16}, {BreadcrumbKind, 16}, {AccordionKind, 16},
		{BadgeKind, 12}, {InputGroupTextKind, 16}, {InputGroupButtonKind, 14}, {AlertKind, 16}, {EmptyKind, 24}, {ItemKind, 16},
	} {
		g.icons = nil
		w := &Widget{Kind: c.kind, Bounds: Rect{W: 300, H: 100}, Text: "Test", Icons: IconSlots{Leading: lucide.Heart}}
		ui.drawControl(r, w)
		if len(g.icons) != 1 || g.icons[0].glyph != lucide.Heart || g.icons[0].bounds.W != c.size {
			t.Fatalf("%s: %+v", c.kind, g.icons)
		}
	}
	for _, kind := range []Kind{ButtonKind, DropdownKind, ToggleKind, ToggleGroupKind} {
		w := &Widget{Kind: kind, Icons: IconSlots{Leading: lucide.Play}}
		width, height := r.MeasureWidget(w)
		if width != 36 || height != 36 {
			t.Fatalf("%s icon-only size %v %v", kind, width, height)
		}
	}
	for _, c := range []struct {
		kind  Kind
		delta float64
	}{{ButtonKind, 16}, {BadgeKind, 16}, {TabKind, 22}, {ToggleKind, 24}, {InputGroupTextKind, 24}, {InputGroupButtonKind, 18}} {
		w := &Widget{Kind: c.kind, Text: "Save"}
		plain, _ := r.MeasureWidget(w)
		w.Icons.Leading = lucide.Save
		icon, _ := r.MeasureWidget(w)
		if math.Abs(icon-plain-c.delta) > 1e-9 {
			t.Fatalf("%s icon width delta %g, want %g", c.kind, icon-plain, c.delta)
		}
	}
}

func TestComponentIconMenuSlotsAndPrecedence(t *testing.T) {
	r, g := componentRenderer(t, NeutralLight())
	slots := IconSlots{Leading: lucide.UserRound, Trailing: lucide.ArrowRight}
	r.DropdownItem(Rect{W: 260, H: 32}, SelectOption{Label: "Profile", Icons: slots, Shortcut: "⌘P", Kind: MenuCheckbox, Checked: true, Children: []SelectOption{{Value: "child", Label: "Child"}}, Variant: Destructive}, State{})
	var leading, trailing, check Rect
	for _, i := range g.icons {
		if i.glyph == lucide.Check {
			check = i.bounds
		}
		if i.glyph == lucide.UserRound {
			leading = i.bounds
			if i.ink != r.Theme.Destructive {
				t.Fatal("destructive menu icon color")
			}
		}
		if i.glyph == lucide.ArrowRight {
			trailing = i.bounds
		}
	}
	// A checkable item with its own icon keeps the icon where its neighbours' are, and
	// its check goes at the row's end, after the submenu's chevron.
	if leading.X != 8 || trailing.X+16 > 200 || check.W == 0 || check.X < 228 {
		t.Fatalf("selection/shortcut/submenu slot collision: %+v", g.icons)
	}
	ui := NewUI()
	g.icons = nil
	called := false
	items := &CommandOptions{Items: []CommandItem{{ID: "a", Text: "Action", Icon: "search", Icons: slots, PaintIcon: func(*Renderer, Rect) { called = true }}}}
	ui.drawCommandItem(r, items, 0, Rect{W: 240, H: 32})
	if !called || len(g.icons) != 1 || g.icons[0].glyph != lucide.ArrowRight {
		t.Fatal("custom icon must take precedence over typed and legacy leading icons")
	}
	picker := &Widget{ID: "picker", Kind: ComboboxKind, Bounds: Rect{W: 200, H: 36}, Combobox: &ComboboxOptions{Options: []ComboboxOption{{Value: "a", Text: "Action", Icons: slots}}}}
	if err := ui.Add(picker); err != nil {
		t.Fatal(err)
	}
	if picker.Combobox.model.Command.Items[0].Icons != slots {
		t.Fatal("combobox discarded icons")
	}
	g.icons, g.labels = nil, nil
	picker.Size = 13
	ui.drawComboboxResults(r, picker, Rect{W: 200, H: 100})
	if len(g.icons) != 2 || g.icons[0].glyph != slots.Leading || g.icons[1].glyph != slots.Trailing || len(g.labels) != 1 || g.labels[0].size != 13 {
		t.Fatalf("combobox paint dropped icons or typography: icons=%+v labels=%+v", g.icons, g.labels)
	}
	selectWidget := &Widget{Choice: "a", Options: []SelectOption{{Value: "a", Label: "Action", Icons: slots}}}
	if selectIcons(selectWidget).Leading != lucide.UserRound {
		t.Fatal("selected option icon missing from trigger")
	}
	selectWidget.Icons = IconSlots{Leading: lucide.Search}
	if selectIcons(selectWidget).Leading != lucide.Search {
		t.Fatal("explicit trigger icon must win")
	}
}

func TestComponentIconsKeepLegacyRendererCalls(t *testing.T) {
	r, g := componentRenderer(t, NeutralLight())
	b := Rect{W: 200, H: 60}
	r.Button(b, "Button", Default, State{})
	r.Badge(b, "Badge", Default)
	r.Toggle(b, "Toggle", Outline, State{})
	r.TabTrigger(b, "Tab", Default, State{})
	r.AccordionTrigger(b, "Accordion", State{})
	r.Breadcrumb(b, "Page", false, State{})
	r.Alert(b, "Alert", "Description", "", Default)
	r.Empty(b, "Empty", "Description", "")
	r.Item(b, "Item", "Description", "", Outline)
	r.SelectItem(b, "Choice", State{})
	if len(g.icons) != 0 || len(g.labels) < 10 {
		t.Fatal("text-only API changed")
	}
}

func TestComponentIconsRetainInteractionTargets(t *testing.T) {
	r, g := componentRenderer(t, NeutralLight())
	ui := NewUI()
	count := 0
	button := &Widget{ID: "action", Kind: ButtonKind, Bounds: Rect{10, 10, 120, 36}, Text: "Save", Icons: IconSlots{Leading: lucide.Save, Trailing: lucide.ArrowRight}, OnEvent: func(e Event) {
		if e.Type == Click {
			count++
		}
	}}
	if err := ui.Add(button); err != nil {
		t.Fatal(err)
	}
	ui.Draw(r)
	for _, icon := range g.icons {
		if hit := ui.hit(icon.bounds.X+8, icon.bounds.Y+8); hit != button {
			t.Fatal("icon intercepted parent hit target")
		}
	}
	ui.PointerDown(20, 20)
	ui.PointerUp(20, 20)
	if count != 1 {
		t.Fatal("button activation changed")
	}
	button.Disabled = true
	ui.PointerDown(20, 20)
	ui.PointerUp(20, 20)
	if count != 1 {
		t.Fatal("disabled icon button activated")
	}
}
