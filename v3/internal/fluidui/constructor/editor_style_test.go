package constructor

import (
	"encoding/json"
	"errors"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// Wrapped text is painted only in a box tall enough for its line, so a rebuild,
// which every step of a theme morph is, must not shrink the box for a moment.
func TestCanvasTextKeepsItsHeightThroughARebuild(t *testing.T) {
	family, _ := skins.Lookup(skins.Australis)
	doc, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditorWithStyle(doc, Style{Skin: family.Skin, Light: family.Light, Dark: family.Dark}, false)
	if err != nil {
		t.Fatal(err)
	}
	e.UI.UseSkinMotion()
	// Like the renderer, this answers for a text size unwrapped: shorter than a line.
	e.UI.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return 200, w.Size * 1.2 }
	e.MorphTheme = func(fluidui.Theme) error { return nil }
	height := func(when string) {
		t.Helper()
		if b, ok := e.UI.Bounds(viewdoc.WidgetID("heading")); !ok || b.H != 39 {
			t.Fatalf("%s: heading bounds %+v, want one 39px line", when, b)
		}
	}
	e.Tick()
	height("first frame")
	e.setTheme(family.Dark)
	for _, step := range []float64{.25, .5, .75} {
		e.ShowTheme(fluidui.MixTheme(family.Light, family.Dark, step))
		e.Tick()
		height("mid-morph")
	}
}

type compactSkin struct{ fluidui.DefaultSkin }

func (compactSkin) Metrics() fluidui.Metrics { return fluidui.Metrics{ButtonHeight: 28} }

func TestProjectThemeReadsTheViewFile(t *testing.T) {
	project := viewdoc.NewProject()
	if family, mode := project.Theme(); family != "" || mode != "" {
		t.Fatalf("project without a theme = %q %q", family, mode)
	}
	project.Extra = map[string]json.RawMessage{"theme": json.RawMessage(`{"family":"australis","mode":"dark"}`)}
	if family, mode := project.Theme(); family != "australis" || mode != "dark" {
		t.Fatalf("theme = %q %q", family, mode)
	}
}

func TestCanvasCompilesWithTheProjectsSkin(t *testing.T) {
	doc, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	style := Style{Skin: compactSkin{}, Light: fluidui.NeutralLight(), Dark: fluidui.NeutralDark()}
	editor, err := NewEditorWithStyle(doc, style, false)
	if err != nil {
		t.Fatal(err)
	}
	save, ok := editor.UI.Lookup(viewdoc.WidgetID("save"))
	if !ok {
		t.Fatal("no button compiled onto the canvas")
	}
	if got := save.Flex.Height.Value; got != 28 {
		t.Fatalf("canvas button height = %v, want the skin's 28", got)
	}
}

func TestToggleThemeKeepsTheProjectsFamily(t *testing.T) {
	doc, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	light, dark := fluidui.NeutralLight(), fluidui.NeutralDark()
	light.Radius, dark.Radius = 3, 4
	editor, err := NewEditorWithStyle(doc, Style{Light: light, Dark: dark}, false)
	if err != nil {
		t.Fatal(err)
	}
	editor.chooseTheme("dark")
	if !editor.Theme.Dark || editor.designTheme().Radius != 4 {
		t.Fatalf("dark theme lost the family: %+v", editor.designTheme().Radius)
	}
	editor.chooseTheme("light")
	if editor.Theme.Dark || editor.designTheme().Radius != 3 {
		t.Fatalf("light theme lost the family: %+v", editor.designTheme().Radius)
	}
}

// morphEditor records what the host's morph was asked for and lets the test play
// its frames, as stage.Stage does.
func morphEditor(t *testing.T) (*Editor, *fluidui.Theme) {
	t.Helper()
	e := tileEditor(t)
	e.style = Style{Light: fluidui.NeutralLight(), Dark: fluidui.NeutralDark()}
	e.own = e.style
	target := new(fluidui.Theme)
	e.MorphTheme = func(theme fluidui.Theme) error { *target = theme; return nil }
	return e, target
}

func TestThemeMorphRecoloursThePanelsAndTheCanvasGoesToItsEnd(t *testing.T) {
	e, target := morphEditor(t)
	light, dark := e.style.Light, e.style.Dark
	// A card's fill is its skin's, from the theme it paints in: the canvas's. The tile's
	// tint is no colour, so it has none of its own.
	card := func() color.NRGBA {
		w, ok := e.UI.Lookup(viewdoc.WidgetID("tile1"))
		if !ok {
			t.Fatal("no card")
		}
		if w.Surface != nil {
			t.Fatalf("the card holds a surface of its own: %+v", w.Surface)
		}
		root, ok := e.UI.Lookup(e.canvasRoot)
		if !ok || root.Theme == nil {
			t.Fatal("the canvas has no theme")
		}
		return root.Theme.Card
	}
	if card() != light.Card {
		t.Fatalf("card starts %v", card())
	}
	e.chooseTheme("dark")
	if *target != dark {
		t.Fatal("Dark did not ask the host to morph to dark")
	}
	if e.Theme != light {
		t.Fatal("the theme snapped ahead of the morph")
	}
	if e.Tick(); e.widgets["editor:theme"].Tooltip != "Appearance: Dark" {
		t.Fatalf("the button says %q for the morph it started", e.widgets["editor:theme"].Tooltip)
	}
	mixed := fluidui.MixTheme(light, dark, .25)
	e.ShowTheme(mixed)
	e.Tick()
	if card() != dark.Card {
		t.Fatalf("mid-morph card is %v, want %v", card(), dark.Card)
	}
	if e.Theme != mixed || e.inspectorDirty || e.libraryDirty {
		t.Fatal("a step should repaint the panels, not rebuild them")
	}
	// Another choice retargets to where the first began.
	e.chooseTheme("light")
	if *target != light {
		t.Fatalf("retarget: dark %v", target.Dark)
	}
	e.ShowTheme(light)
	if !e.inspectorDirty || !e.libraryDirty {
		t.Fatal("the morph's end should rebuild what compiled the theme")
	}
	e.Tick()
	if card() != light.Card {
		t.Fatalf("card ends %v", card())
	}
}

func TestReducedMotionThemeChangeIsCompleteAtOnce(t *testing.T) {
	e, _ := morphEditor(t)
	// A host with no motion to run shows the target from inside MorphTheme.
	e.MorphTheme = func(theme fluidui.Theme) error { e.ShowTheme(theme); return nil }
	e.chooseTheme("dark")
	if e.Theme != e.style.Dark || !e.inspectorDirty {
		t.Fatal("an immediate change must finish like a morph's end")
	}
}

func TestFailedMorphKeepsTheAppearance(t *testing.T) {
	e, _ := morphEditor(t)
	e.MorphTheme = func(fluidui.Theme) error { return errors.New("refused") }
	e.chooseTheme("dark")
	if e.Tick(); e.Theme.Dark || e.Status != "refused" {
		t.Fatalf("dark %v, status %q", e.Theme.Dark, e.Status)
	}
}
