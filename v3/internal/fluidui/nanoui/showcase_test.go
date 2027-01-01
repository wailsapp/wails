package nanoui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestShowcaseLayoutIncludesEveryCardSurface(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
		t.Fatal(err)
	}
	ids := []string{
		"nanoui-card-overview", "nanoui-card-states", "nanoui-card-nested",
		"nanoui-card-edge", "nanoui-card-copy", "nanoui-card-tokens",
	}
	for _, id := range ids {
		bounds, ok := view.Bounds(id)
		if !ok {
			t.Fatalf("%s is missing", id)
		}
		if bounds.W <= 0 || bounds.H <= 0 {
			t.Fatalf("%s bounds = %v", id, bounds)
		}
		if bounds.X < 0 || bounds.X+bounds.W > ShowcaseWidth {
			t.Fatalf("%s extends beyond the board: %v", id, bounds)
		}
	}
	first, _ := view.Bounds("nanoui-card-overview")
	second, _ := view.Bounds("nanoui-card-states")
	third, _ := view.Bounds("nanoui-card-nested")
	if !(first.X < second.X && second.X < third.X) {
		t.Fatalf("card order: %v %v %v", first, second, third)
	}
}

func TestShowcaseCardsUseNanoUITheme(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"nanoui-card-overview", "nanoui-card-edge::empty"} {
		widget, ok := view.Lookup(id)
		if !ok {
			t.Fatalf("%s is missing", id)
		}
		if widget.Paint == nil {
			t.Fatalf("%s has no card surface painter", id)
		}
	}
}

func TestShowcaseContentFitsInsideCards(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
		t.Fatal(err)
	}
	lastChild := map[string]string{
		"nanoui-card-overview": "nanoui-card-overview::actions",
		"nanoui-card-states":   "nanoui-card-states::disabled",
		"nanoui-card-nested":   "nanoui-card-nested::inner",
		"nanoui-card-edge":     "nanoui-card-edge::pair",
		"nanoui-card-copy":     "nanoui-card-copy::note",
		"nanoui-card-tokens":   "nanoui-card-tokens::hint",
	}
	for cardID, childID := range lastChild {
		card, _ := view.Bounds(cardID)
		child, ok := view.Bounds(childID)
		if !ok {
			t.Fatalf("%s is missing", childID)
		}
		if child.Y+child.H > card.Y+card.H {
			t.Errorf("%s overflows %s: child bottom %v, card bottom %v", childID, cardID, child.Y+child.H, card.Y+card.H)
		}
		if child.X+child.W > card.X+card.W {
			t.Errorf("%s overflows %s horizontally: child right %v, card right %v", childID, cardID, child.X+child.W, card.X+card.W)
		}
	}
}

func TestShowcaseIncludesScrollViewStates(t *testing.T) {
	view := fluidui.NewUI()
	view.SetSkin(Skin())
	if err := view.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"scroll-view-normal", "scroll-view-focus", "scroll-view-disabled",
		"scroll-view-active", "scroll-view-bottom",
	} {
		widget, ok := view.Lookup(id)
		if !ok || widget.Kind != fluidui.ScrollAreaKind {
			t.Fatalf("%s missing or not a native scroll area", id)
		}
		if _, ok := view.Bounds(id); !ok {
			t.Fatalf("%s has no layout bounds", id)
		}
	}
	if err := view.Focus("scroll-view-focus"); err != nil {
		t.Fatal(err)
	}
}

func TestShowcaseIncludesHorizontalAndVerticalDividers(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"nanoui-divider-horizontal", "nanoui-divider-vertical"} {
		widget, ok := view.Lookup(id)
		if !ok || widget.Paint == nil {
			t.Fatalf("%s missing or has no paint function", id)
		}
		bounds, ok := view.Bounds(id)
		if !ok || bounds.W <= 0 || bounds.H <= 0 {
			t.Fatalf("%s bounds = %+v, present=%t", id, bounds, ok)
		}
	}
}

func TestShowcaseIncludesTextTreatments(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id     string
		size   float64
		weight int
	}{
		{"nanoui-text-large-title::sample", 28, 700},
		{"nanoui-text-title-sample::sample", 20, 600},
		{"nanoui-text-headline::sample", 17, 600},
		{"nanoui-text-body::sample", 13, 400},
		{"nanoui-text-caption::sample", 11, 400},
	} {
		widget, ok := view.Lookup(tc.id)
		if !ok {
			t.Fatalf("%s is missing", tc.id)
		}
		if widget.Kind != fluidui.TextKind || widget.FontFamily != fluidui.SansFont ||
			widget.Size != tc.size || widget.Weight != tc.weight {
			t.Fatalf("%s = kind %q family %q size %g weight %d", tc.id,
				widget.Kind, widget.FontFamily, widget.Size, widget.Weight)
		}
		if bounds, ok := view.Bounds(tc.id); !ok || bounds.W <= 0 || bounds.H <= 0 {
			t.Fatalf("%s bounds = %+v, present=%t", tc.id, bounds, ok)
		}
	}
	for _, id := range []string{
		"nanoui-text-tone-default::sample", "nanoui-text-tone-muted::sample",
		"nanoui-text-tone-primary::sample", "nanoui-text-tone-destructive::sample",
		"nanoui-text-weight-regular::sample", "nanoui-text-weight-semibold::sample",
	} {
		if _, ok := view.Lookup(id); !ok {
			t.Fatalf("%s is missing", id)
		}
	}
}

func TestShowcaseIncludesIconStates(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"nanoui-icon-size-12::icon", "nanoui-icon-size-16::icon", "nanoui-icon-size-24::icon",
		"nanoui-icon-weight-regular::icon", "nanoui-icon-weight-bold::icon",
		"nanoui-icon-frame-none::icon", "nanoui-icon-frame-24::glyph", "nanoui-icon-frame-32::glyph",
		"nanoui-icon-toolbar-search::icon", "nanoui-icon-color-default", "nanoui-icon-color-accent",
	} {
		widget, ok := view.Lookup(id)
		if !ok || widget.Kind != fluidui.CustomKind || widget.Paint == nil {
			t.Fatalf("%s missing or not an icon leaf", id)
		}
		if widget.Accessibility == nil || widget.Accessibility.Role != fluidui.AccessibilityPresentation {
			t.Fatalf("%s accessibility = %#v, want decorative", id, widget.Accessibility)
		}
		if bounds, ok := view.Bounds(id); !ok || bounds.W <= 0 || bounds.H <= 0 {
			t.Fatalf("%s bounds = %+v, present=%t", id, bounds, ok)
		}
	}

	for id, want := range map[string]float64{
		"nanoui-icon-size-12::icon":      12,
		"nanoui-icon-size-16::icon":      16,
		"nanoui-icon-size-24::icon":      24,
		"nanoui-icon-frame-24::glyph":    24,
		"nanoui-icon-frame-32::glyph":    32,
		"nanoui-icon-toolbar-bell::icon": 28,
	} {
		widget, ok := view.Lookup(id)
		if !ok || widget.Flex == nil || widget.Flex.Width != fluidui.Px(want) || widget.Flex.Height != fluidui.Px(want) {
			t.Fatalf("%s flex = %+v, want a %g px square", id, widget, want)
		}
	}

	section, ok := view.Bounds("nanoui-icon-section")
	if !ok {
		t.Fatal("icon section has no layout bounds")
	}
	if section.W <= 0 || section.X < 0 || section.X+section.W > ShowcaseWidth {
		t.Fatalf("icon section bounds = %+v", section)
	}
	for cardID, lastID := range map[string]string{
		"nanoui-icon-metrics": "nanoui-icon-weight-bold",
		"nanoui-icon-frames":  "nanoui-icon-colors-row",
	} {
		card, _ := view.Bounds(cardID)
		last, ok := view.Bounds(lastID)
		if !ok {
			t.Fatalf("%s is missing", lastID)
		}
		if last.Y+last.H > card.Y+card.H || last.X+last.W > card.X+card.W {
			t.Errorf("%s overflows %s: last %+v, card %+v", lastID, cardID, last, card)
		}
	}
}

func TestDemoIncludesTextAndScrollSections(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewDemo()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 900, H: 900}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"text-scale-large", "text-tone-primary", "text-weight-semibold",
		"scroll-view-normal", "scroll-view-focus", "scroll-view-disabled",
		"scroll-view-active", "scroll-view-bottom",
	} {
		if _, ok := view.Lookup(id); !ok {
			t.Fatalf("%s is missing", id)
		}
	}
}
