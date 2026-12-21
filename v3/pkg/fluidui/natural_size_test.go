package fluidui_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

const prose = "The quick brown fox jumps over the lazy dog, and then the dog gets up and does it back."

// sized lays a tree out as a window does before it knows its size, and measures it.
func sized(t *testing.T, skin string, tree func() fluidui.Element) *fluidui.UI {
	t.Helper()
	family, _ := skins.Lookup(skin)
	renderer, err := testrender.New(1, 1, 2, family.Light)
	if err != nil {
		t.Skip("no CPU renderer here: ", err)
	}
	t.Cleanup(renderer.Close)
	view := fluidui.NewUI()
	t.Cleanup(view.Close)
	view.SetSkin(family.Skin)
	view.SetRendererMeasurer(renderer)
	if err := view.AddTree(tree()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	return view
}

func natural(view *fluidui.UI, width, height float64) (float64, float64) {
	return view.NaturalSize(uihost.Key{}, width, height)
}

func paragraph(id string) fluidui.Element {
	return fluidui.NewTypography(strings.Repeat(prose+" ", 3), fluidui.TypographyProps{Style: fluidui.Paragraph}).ID(id)
}

func TestTextWrapsAtAFixedWidthAndTheHeightFollows(t *testing.T) {
	view := sized(t, skins.Borealis, func() fluidui.Element {
		return fluidui.FlexColumn(paragraph("text"), fluidui.Button("OK").ID("ok")).ID("root").Padding(16).Gap(8)
	})
	freeWidth, oneLine := natural(view, 0, 0)
	_, wide := natural(view, 900, 0)
	_, narrow := natural(view, 420, 0)
	_, narrower := natural(view, 210, 0)
	if freeWidth < 900 {
		t.Fatalf("free, text keeps to one line, so it should be wide: %v", freeWidth)
	}
	if !(oneLine <= wide && wide < narrow && narrow < narrower) {
		t.Fatalf("height should follow the wrapping: one line %v, 900 %v, 420 %v, 210 %v", oneLine, wide, narrow, narrower)
	}
	if err := view.Layout(fluidui.Rect{W: 420, H: math.Ceil(narrow)}); err != nil {
		t.Fatal(err)
	}
	button, _ := view.Lookup("ok")
	if bottom := button.Bounds.Y + button.Bounds.H + 16; math.Abs(bottom-narrow) > 1 {
		t.Fatalf("the window would be %v high for a button ending at %v", narrow, bottom)
	}
}

// Every skin has its own padding and control sizes, and the page must fit in each.
func TestContentFitsInEverySkin(t *testing.T) {
	sizes := map[string][2]float64{}
	for _, skin := range []string{skins.Borealis, skins.Australis} {
		t.Run(skin, func(t *testing.T) {
			view := sized(t, skin, func() fluidui.Element {
				return fluidui.FlexColumn(
					fluidui.Text("A title for the window").ID("title"),
					fluidui.Input().ID("name").Placeholder("Your name").Fluid(),
					fluidui.FlexRow(fluidui.Button("Save").ID("save"), fluidui.Button("Cancel").ID("cancel").Variant(fluidui.Outline)).ID("buttons").Gap(8),
				).ID("root").Padding(24).Gap(12).Width(fluidui.Percent(100)).Height(fluidui.Percent(100))
			})
			width, height := natural(view, 0, 0)
			sizes[skin] = [2]float64{width, height}
			if err := view.Layout(fluidui.Rect{W: math.Ceil(width), H: math.Ceil(height)}); err != nil {
				t.Fatal(err)
			}
			buttons, _ := view.Lookup("buttons")
			cancel, _ := view.Lookup("cancel")
			if bottom := buttons.Bounds.Y + buttons.Bounds.H + 24; math.Abs(bottom-height) > 1 {
				t.Fatalf("content ends at %v in a window %v high", bottom, height)
			}
			if right := cancel.Bounds.X + cancel.Bounds.W; right > math.Ceil(width)-24+1 {
				t.Fatalf("the last button ends at %v in a window %v wide", right, width)
			}
		})
	}
	if sizes[skins.Borealis] == sizes[skins.Australis] {
		t.Fatal("the skins have different control sizes, so they should measure differently:", sizes)
	}
}

func TestAGrowFilledPageAsksForItsContent(t *testing.T) {
	view := sized(t, skins.Borealis, func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("Note").ID("title"),
			fluidui.Textarea().ID("body").Fluid().Grow(1),
			fluidui.FlexRow().ID("spare").Grow(1),
		).ID("root").Padding(24).Gap(12).Width(fluidui.Percent(100)).Height(fluidui.Percent(100))
	})
	width, height := natural(view, 0, 0)
	if width < 240+48 || height < 64+48 || height >= 400 {
		t.Fatalf("a page of Grow should ask for what is in it, not nothing or everything: %v by %v", width, height)
	}
}

func TestATreeWithNoNaturalSizeSaysSo(t *testing.T) {
	view := sized(t, skins.Borealis, func() fluidui.Element {
		return fluidui.FlexColumn(fluidui.FlexRow().ID("spare").Grow(1)).ID("root").Width(fluidui.Percent(100)).Height(fluidui.Percent(100))
	})
	if width, height := natural(view, 0, 0); width != 0 || height != 0 {
		t.Fatalf("%v by %v", width, height)
	}
}

func TestAScrollingListAsksForItsRowsWithinLimits(t *testing.T) {
	list := func(count int) *fluidui.UI {
		rows := make([]string, count)
		for i := range rows {
			rows[i] = fmt.Sprint("Row ", i)
		}
		return sized(t, skins.Borealis, func() fluidui.Element {
			return fluidui.FlexColumn(fluidui.List(fluidui.NewProperty(rows), func(s string) fluidui.Element { return fluidui.Text(s).ID("text") }).ID("rows").Element).ID("root").Padding(12)
		})
	}
	_, empty := natural(list(0), 0, 0)
	_, few := natural(list(8), 0, 0)
	_, many := natural(list(5000), 0, 0)
	if empty != 120+24 {
		t.Fatalf("an empty list should still be somewhere to look: %v", empty)
	}
	if few <= empty || few >= many {
		t.Fatalf("eight rows should be between: %v, %v, %v", empty, few, many)
	}
	if many != 400+24 {
		t.Fatalf("a long list scrolls, so it should not ask for every row: %v", many)
	}
}

func TestAScrollAreaAsksForWhatItHolds(t *testing.T) {
	view := sized(t, skins.Borealis, func() fluidui.Element {
		return fluidui.ScrollArea(fluidui.FlexColumn(fluidui.Button("A button").ID("a"), fluidui.Text("Some text").ID("b")).ID("lines")).ID("scroll")
	})
	width, height := natural(view, 0, 0)
	if width <= 0 || width > 300 || height <= 0 || height >= 120 {
		t.Fatalf("it should fit a button and a line: %v by %v", width, height)
	}
}

func TestAFixedSizeInTheTreeStands(t *testing.T) {
	view := sized(t, skins.Borealis, func() fluidui.Element { return fluidui.Card().ID("root").Size(200, 100) })
	if width, height := natural(view, 0, 0); width != 200 || height != 100 {
		t.Fatalf("%v by %v", width, height)
	}
}

func TestMeasuringLeavesTheLayoutAlone(t *testing.T) {
	view := sized(t, skins.Borealis, func() fluidui.Element {
		return fluidui.FlexColumn(fluidui.Text("Title").ID("title"), fluidui.Textarea().ID("body").Fluid().Grow(1)).ID("root").Width(fluidui.Percent(100)).Height(fluidui.Percent(100))
	})
	before, _ := view.Lookup("body")
	bounds := before.Bounds
	natural(view, 0, 0)
	natural(view, 300, 0)
	after, _ := view.Lookup("body")
	if after.Bounds != bounds {
		t.Fatalf("%v became %v", bounds, after.Bounds)
	}
	if err := view.Layout(fluidui.Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	if after, _ = view.Lookup("body"); after.Bounds != bounds {
		t.Fatalf("a later layout gave %v, not %v", after.Bounds, bounds)
	}
}
