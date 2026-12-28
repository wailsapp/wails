package fluidui

import "testing"

func TestPortalPointerAndFocusEscapeOuterScrollClip(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "outer", Kind: ScrollAreaKind, Bounds: Rect{10, 10, 120, 80}, ContentHeight: 400})
	addWidget(t, ui, &Widget{ID: "popup", Parent: "outer", Kind: PopoverKind, Bounds: Rect{150, 100, 160, 100}})
	addWidget(t, ui, &Widget{ID: "button", Parent: "popup", Kind: ButtonKind, Bounds: Rect{12, 12, 100, 36}, Text: "Inside popup"})
	if err := ui.OpenOverlay("popup"); err != nil {
		t.Fatal(err)
	}
	if ui.byID["outer"].ScrollY != 0 {
		t.Fatal("portal focus scrolled its outside ancestor")
	}
	b, _ := ui.Bounds("button")
	if got := ui.hit(b.X+4, b.Y+4); got == nil || got.ID != "button" {
		t.Fatal("visible portal child cannot receive pointer outside scroll clip")
	}
	// A scroll area inside the portal still owns its descendant clip.
	addWidget(t, ui, &Widget{ID: "inner", Parent: "popup", Kind: ScrollAreaKind, Bounds: Rect{0, 60, 60, 30}, ContentHeight: 100})
	addWidget(t, ui, &Widget{ID: "clipped", Parent: "inner", Kind: ButtonKind, Bounds: Rect{0, 40, 50, 36}})
	b, _ = ui.Bounds("clipped")
	if ui.pointVisible(ui.byID["clipped"], b.X+2, b.Y+2) {
		t.Fatal("inner portal scroll clip was skipped")
	}
}

func TestPortalPointerEscapesCarouselButNotSlideAvailability(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "carousel", Kind: CarouselKind, Bounds: Rect{10, 10, 120, 80}})
	addWidget(t, ui, &Widget{ID: "slide", Kind: FlexKind, Parent: "carousel"})
	addWidget(t, ui, &Widget{ID: "second", Kind: FlexKind, Parent: "carousel"})
	addWidget(t, ui, &Widget{ID: "popup", Parent: "slide", Kind: PopoverKind, Bounds: Rect{140, 20, 160, 100}})
	addWidget(t, ui, &Widget{ID: "button", Parent: "popup", Kind: ButtonKind, Bounds: Rect{12, 12, 100, 36}})
	if err := ui.Layout(Rect{W: 500, H: 400}); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenOverlay("popup"); err != nil {
		t.Fatal(err)
	}
	b, _ := ui.Bounds("button")
	if !ui.pointVisible(ui.byID["button"], b.X+2, b.Y+2) {
		t.Fatal("portal remained clipped to carousel")
	}
	if err := ui.SetCarouselIndex("carousel", 1); err != nil {
		t.Fatal(err)
	}
	if ui.available(ui.byID["button"]) {
		t.Fatal("inactive slide's popup is interactive")
	}
}
