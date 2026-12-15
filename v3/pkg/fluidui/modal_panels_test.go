package fluidui

import (
	"math"
	"testing"
)

func TestSheetViewportEdgesAndResize(t *testing.T) {
	for _, side := range []SheetSide{SheetRight, SheetLeft, SheetTop, SheetBottom} {
		t.Run(string(side), func(t *testing.T) {
			ui := NewUI()
			sheet := &Widget{ID: "sheet", Kind: SheetKind, Text: "Edit profile", Sheet: &SheetOptions{Side: side, Extent: 200}}
			addWidget(t, ui, sheet)
			addWidget(t, ui, &Widget{ID: "field", Parent: "sheet", Kind: InputKind, Bounds: Rect{16, 80, 100, 36}})
			for _, viewport := range []Rect{{20, 30, 900, 650}, {0, 0, 420, 360}, {10, 15, 130, 110}} {
				if err := ui.Layout(viewport); err != nil {
					t.Fatal(err)
				}
				b, _ := ui.Bounds("sheet")
				want := viewport
				if side == SheetRight || side == SheetLeft {
					want.W = min(200, viewport.W)
					if side == SheetRight {
						want.X += viewport.W - want.W
					}
				} else {
					want.H = min(200, viewport.H)
					if side == SheetBottom {
						want.Y += viewport.H - want.H
					}
				}
				if b != want {
					t.Fatalf("bounds=%+v, want %+v", b, want)
				}
				dx, dy := modalBorderOffset(sheet)
				field, _ := ui.Bounds("field")
				if field.X != b.X+dx+16 || field.Y != b.Y+dy+80 {
					t.Fatalf("incorrect border origin: %+v", field)
				}
				close, _ := ui.Bounds("sheet::close")
				innerWidth, _ := modalInnerSize(sheet)
				if close.X != b.X+dx+innerWidth-32 || close.Y != b.Y+dy+16 {
					t.Fatalf("close button was not anchored: %+v", close)
				}
			}
		})
	}
}

func TestSheetDefaultResponsiveWidth(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "sheet", Kind: SheetKind, HideClose: true}
	addWidget(t, ui, w)
	for _, tc := range []struct{ viewport, want float64 }{{1200, 384}, {772, 384}, {640, 384}, {639, 479.25}, {420, 315}} {
		if err := ui.Layout(Rect{W: tc.viewport, H: 500}); err != nil {
			t.Fatal(err)
		}
		if w.Bounds.W != tc.want || w.Bounds.X != tc.viewport-tc.want || w.Bounds.H != 500 {
			t.Fatalf("viewport %v: %+v, want width %v", tc.viewport, w.Bounds, tc.want)
		}
	}
	if ui.byID["sheet::close"] != nil {
		t.Fatal("HideClose generated a close button")
	}
}

func TestSheetNestedInScrolledContentRemainsViewportAnchored(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{70, 90, 300, 180}, ContentHeight: 800})
	sheet := &Widget{ID: "sheet", Parent: "scroll", Kind: SheetKind, Sheet: &SheetOptions{Side: SheetBottom, Extent: 180}}
	addWidget(t, ui, sheet)
	addWidget(t, ui, &Widget{ID: "inside", Parent: "sheet", Kind: ButtonKind, Bounds: Rect{16, 16, 100, 36}})
	if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	_ = ui.ScrollTo("scroll", 0, 300)
	b, _ := ui.Bounds("sheet")
	inside, _ := ui.Bounds("inside")
	if b != (Rect{0, 420, 800, 180}) || inside.X != 16 || inside.Y != 437 {
		t.Fatalf("viewport modal inherited scroll: panel=%+v child=%+v", b, inside)
	}
}

func TestAlertDialogRequiresExplicitCancelFocusAndOutsideDoesNotDismiss(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "trigger", Kind: ButtonKind, Bounds: Rect{0, 0, 100, 36}, Trigger: "alert"})
	alert := &Widget{ID: "alert", Kind: AlertDialogKind, Bounds: Rect{W: 400, H: 200}, AlertDialog: &AlertDialogOptions{CancelID: "cancel"}}
	addWidget(t, ui, alert)
	// The destructive action is deliberately registered before the cancel.
	addWidget(t, ui, &Widget{ID: "action", Parent: "alert", Kind: ButtonKind, Text: "Delete", Variant: Destructive, CloseTarget: "alert", Bounds: Rect{180, 120, 100, 36}})
	addWidget(t, ui, &Widget{ID: "cancel", Parent: "alert", Kind: ButtonKind, Text: "Cancel", Variant: Outline, CloseTarget: "alert", Bounds: Rect{60, 120, 100, 36}})
	_ = ui.Layout(Rect{W: 800, H: 600})
	ui.KeyDown(KeyTab, false)
	ui.KeyDown(KeyEnter, false)
	if !alert.Open || ui.focused != "cancel" {
		t.Fatalf("open=%v focus=%q", alert.Open, ui.focused)
	}
	ui.PointerDown(10, 10)
	ui.PointerUp(10, 10)
	if !alert.Open || ui.focused != "cancel" {
		t.Fatalf("outside press dismissed or stole focus: open=%v focus=%q", alert.Open, ui.focused)
	}
	for _, reverse := range []bool{false, true} {
		for i := 0; i < 5; i++ {
			ui.KeyDown(KeyTab, reverse)
			if !ui.descendant(ui.byID[ui.focused], "alert") {
				t.Fatal("alert dialog focus escaped")
			}
		}
	}
	ui.KeyDown(KeyEscape, false)
	if alert.Open || ui.focused != "trigger" {
		t.Fatal("Escape did not close and restore trigger focus")
	}
	_ = ui.OpenOverlay("alert")
	ui.KeyDown(KeyEnter, false)
	if alert.Open || ui.focused != "trigger" {
		t.Fatal("cancel did not close and restore focus")
	}
}

func TestAlertDialogMissingOrDisabledCancelNeverFocusesAction(t *testing.T) {
	for _, cancelID := range []string{"", "missing", "cancel", "outside"} {
		t.Run(cancelID, func(t *testing.T) {
			ui := NewUI()
			addWidget(t, ui, &Widget{ID: "outside", Kind: ButtonKind})
			alert := &Widget{ID: "alert", Kind: AlertDialogKind, AlertDialog: &AlertDialogOptions{CancelID: cancelID}}
			addWidget(t, ui, alert)
			addWidget(t, ui, &Widget{ID: "action", Kind: ButtonKind, Parent: "alert", CloseTarget: "alert"})
			addWidget(t, ui, &Widget{ID: "cancel", Kind: ButtonKind, Parent: "alert", Disabled: true, CloseTarget: "alert"})
			if err := ui.OpenOverlay("alert"); err != nil {
				t.Fatal(err)
			}
			if ui.focused != "alert" {
				t.Fatalf("unsafe initial focus %q", ui.focused)
			}
		})
	}
}

func TestModalPanelsRespectCallbacksAndDisabled(t *testing.T) {
	for _, kind := range []Kind{SheetKind, AlertDialogKind} {
		t.Run(string(kind), func(t *testing.T) {
			ui := NewUI()
			panel := &Widget{ID: "panel", Kind: kind, Disabled: true}
			addWidget(t, ui, panel)
			if err := ui.OpenOverlay("panel"); err == nil {
				t.Fatal("disabled panel opened")
			}
			panel.Disabled = false
			panel.OnEvent = func(e Event) {
				if e.Type == OpenChange && e.Value == true {
					_ = ui.CloseOverlay("panel")
				}
			}
			if err := ui.OpenOverlay("panel"); err != nil {
				t.Fatal(err)
			}
			if panel.Open || ui.descendant(ui.byID[ui.focused], "panel") {
				t.Fatal("open callback could not close panel")
			}
			panel.OnEvent = nil
			_ = ui.OpenOverlay("panel")
			panel.OnEvent = func(e Event) {
				if e.Type == OpenChange && e.Value == false {
					_ = ui.OpenOverlay("panel")
				}
			}
			_ = ui.CloseOverlay("panel")
			if !panel.Open || ui.topModal() != panel {
				t.Fatal("close callback reopening lost stack ownership")
			}
		})
	}
}

func TestModalPanelValidation(t *testing.T) {
	for _, w := range []*Widget{
		{ID: "bad", Kind: SheetKind, Sheet: &SheetOptions{Side: "diagonal"}},
		{ID: "bad", Kind: SheetKind, Sheet: &SheetOptions{Extent: -1}},
		{ID: "bad", Kind: SheetKind, Sheet: &SheetOptions{Extent: math.NaN()}},
		{ID: "bad", Kind: AlertDialogKind, AlertDialog: &AlertDialogOptions{CancelID: "bad"}},
		{ID: "bad", Kind: AlertDialogKind, Bounds: Rect{W: math.Inf(1)}},
	} {
		ui := NewUI()
		if err := ui.Add(w); err == nil {
			t.Fatalf("accepted invalid modal %#v", w)
		}
		if ui.byID[w.ID] != nil {
			t.Fatal("failed validation partially registered modal")
		}
	}
}

func TestModalPanelFooterTracksViewportAndAlertResponsiveOrder(t *testing.T) {
	for _, kind := range []Kind{SheetKind, AlertDialogKind} {
		t.Run(string(kind), func(t *testing.T) {
			ui := NewUI()
			panel := &Widget{ID: "panel", Kind: kind, Text: "Heading", Sheet: &SheetOptions{FooterID: "footer"}, AlertDialog: &AlertDialogOptions{FooterID: "footer"}}
			addWidget(t, ui, panel)
			style := &FlexStyle{Direction: Row, Gap: 77}
			footer := &Widget{ID: "footer", Kind: FlexKind, Parent: "panel", Flex: style}
			addWidget(t, ui, footer)
			addWidget(t, ui, &Widget{ID: "cancel", Kind: ButtonKind, Parent: "footer", Bounds: Rect{W: 80, H: 36}})
			addWidget(t, ui, &Widget{ID: "action", Kind: ButtonKind, Parent: "footer", Bounds: Rect{W: 100, H: 36}})
			for _, v := range []Rect{{W: 800, H: 600}, {W: 420, H: 400}} {
				if err := ui.Layout(v); err != nil {
					t.Fatal(err)
				}
				innerW, innerH := modalInnerSize(panel)
				padding := 24.
				if kind == SheetKind {
					padding = 16
				}
				if footer.Bounds.X != padding || footer.Bounds.W != innerW-2*padding || footer.Bounds.Y+footer.Bounds.H != innerH-padding {
					t.Fatalf("footer failed anchor: %+v panel=%+v", footer.Bounds, panel.Bounds)
				}
				if footer.Flex != style || style.Gap != 77 || style.Direction != Row {
					t.Fatal("managed footer mutated caller style")
				}
				cancel, action := ui.byID["cancel"].Bounds, ui.byID["action"].Bounds
				if kind == SheetKind && !(cancel.Y < action.Y && cancel.W == footer.Bounds.W) {
					t.Fatal("sheet footer is not a stretching column")
				}
				if kind == AlertDialogKind {
					if v.W >= 640 && !(cancel.Y == action.Y && cancel.X < action.X) {
						t.Fatalf("desktop footer: cancel=%+v action=%+v", cancel, action)
					}
					if v.W < 640 && !(cancel.Y > action.Y && cancel.W == footer.Bounds.W) {
						t.Fatalf("narrow footer: cancel=%+v action=%+v", cancel, action)
					}
				}
			}
		})
	}
}

func TestSmallAlertFooterEqualColumnsAndWrappedRows(t *testing.T) {
	ui := NewUI()
	panel := &Widget{ID: "alert", Kind: AlertDialogKind, Text: "Confirm", AlertDialog: &AlertDialogOptions{Small: true, FooterID: "footer"}}
	addWidget(t, ui, panel)
	footer := &Widget{ID: "footer", Kind: FlexKind, Parent: "alert"}
	addWidget(t, ui, footer)
	for _, id := range []string{"one", "two", "three"} {
		addWidget(t, ui, &Widget{ID: id, Kind: ButtonKind, Parent: "footer", Bounds: Rect{W: 80, H: 36}})
	}
	_ = ui.Layout(Rect{W: 800, H: 600})
	one, two, three := ui.byID["one"].Bounds, ui.byID["two"].Bounds, ui.byID["three"].Bounds
	if panel.Bounds.W != 320 || one.W != two.W || one.W != (footer.Bounds.W-8)/2 || three.Y != 44 || footer.Bounds.H != 80 {
		t.Fatalf("compact footer: panel=%+v footer=%+v controls=%+v %+v %+v", panel.Bounds, footer.Bounds, one, two, three)
	}
}

func TestHorizontalSheetContentHeightFollowsHeaderAndFooterSlots(t *testing.T) {
	for _, tc := range []struct {
		name, title string
		footer      bool
		want        float64
	}{{"empty", "", false, 1}, {"header", "Heading", false, 54}, {"footer", "", true, 69}, {"header-and-footer", "Heading", true, 138}} {
		t.Run(tc.name, func(t *testing.T) {
			ui := NewUI()
			panel := &Widget{ID: "sheet", Kind: SheetKind, Text: tc.title, Sheet: &SheetOptions{Side: SheetTop, FooterID: "footer"}}
			addWidget(t, ui, panel)
			if tc.footer {
				addWidget(t, ui, &Widget{ID: "footer", Kind: FlexKind, Parent: "sheet"})
				addWidget(t, ui, &Widget{ID: "action", Kind: ButtonKind, Parent: "footer", Bounds: Rect{W: 80, H: 36}})
			}
			if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
				t.Fatal(err)
			}
			if panel.Bounds.H != tc.want {
				t.Fatalf("sheet height=%v, want %v", panel.Bounds.H, tc.want)
			}
		})
	}
}
