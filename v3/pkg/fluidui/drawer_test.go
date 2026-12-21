package fluidui

import (
	"math"
	"testing"
	"time"
)

func drawerTestUI(t *testing.T) (*UI, *Renderer, *recordingGPU) {
	t.Helper()
	r, g := gpuRoutingRenderer(t, 800, 600, 1, NeutralLight())
	ui := NewUI()
	ui.MeasureWidget = r.MeasureWidget
	if err := ui.Layout(Rect{0, 0, 800, 600}); err != nil {
		t.Fatal(err)
	}
	return ui, r, g
}

func TestDrawerValidationIsAtomic(t *testing.T) {
	cases := []DrawerOptions{
		{ID: ""}, {ID: "drawer", Side: "middle"}, {ID: "drawer", SnapPoints: []float64{0}},
		{ID: "drawer", SnapPoints: []float64{.5, .25}}, {ID: "drawer", SnapPoints: []float64{.5, .5}},
		{ID: "drawer", SnapPoints: []float64{1.1}}, {ID: "drawer", SnapPoints: []float64{math.NaN()}},
		{ID: "drawer", InitialSnap: 2}, {ID: "drawer", AnimationDuration: -time.Millisecond},
		{ID: "drawer", Content: []Element{idButton("drawer::handle", "Duplicate")}},
	}
	for _, options := range cases {
		ui, _, _ := drawerTestUI(t)
		if _, err := ui.AddDrawer(options); err == nil {
			t.Fatalf("invalid options accepted: %+v", options)
		}
		if len(ui.widgets) != 0 {
			t.Fatal("failed drawer registration left widgets behind")
		}
	}
}

func TestDrawerKeyboardFocusAndModalDismissal(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	opener := idButton("open", "Open").Trigger("drawer").WithBounds(Rect{20, 20, 100, 36})
	if err := ui.AddTree(opener); err != nil {
		t.Fatal(err)
	}
	changes := 0
	d, err := ui.AddDrawer(DrawerOptions{ID: "drawer", Title: "Edit settings", Description: "These are real native controls.",
		Content: []Element{idInput("name").Value("Lea").Height(Px(36)).NoShrink()},
		Footer:  []Element{idButton("cancel", "Cancel").CloseTarget("drawer")},
		OnEvent: func(e Event) {
			if e.Type == Change {
				snap := e.Value.(DrawerSnap)
				if snap.Extent <= 0 {
					t.Fatal("snap event has no extent")
				}
				changes++
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus("open"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	if !d.Root().Open || ui.Focused() != d.HandleID {
		t.Fatalf("open did not focus handle: open=%v focus=%q", d.Root().Open, ui.Focused())
	}
	if d.Root().Bounds.H != 300 || d.Root().Bounds.Y != 300 {
		t.Fatalf("initial snap: %+v", d.Root().Bounds)
	}
	ui.KeyDown(KeyUp, false)
	if d.SnapPoint() != 1 || d.Root().Bounds.H != 510 {
		t.Fatalf("Up did not expand drawer: %+v", d.Root().Bounds)
	}
	if ui.Focused() != d.HandleID {
		t.Fatal("snap change lost focus")
	}
	ui.KeyDown(KeyHome, false)
	ui.KeyDown(KeyEnd, false)
	if changes != 3 {
		t.Fatalf("snap changes=%d", changes)
	}
	if err := ui.Focus("name"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyHome, false)
	if d.SnapPoint() != 1 {
		t.Fatal("editing a field changed drawer size")
	}
	ui.KeyDown(KeyEscape, false)
	if d.Root().Open || ui.Focused() != "open" {
		t.Fatalf("Escape failed to restore focus: open=%v focus=%q", d.Root().Open, ui.Focused())
	}
	if err := d.Open(); err != nil {
		t.Fatal(err)
	}
	ui.PointerDown(25, 25)
	ui.PointerUp(25, 25)
	if d.Root().Open || ui.Focused() != "open" {
		t.Fatal("outside dismissal activated the underlying trigger or lost focus")
	}
	if err := d.SetSnapPoint(20); err == nil {
		t.Fatal("invalid snap index accepted")
	}
	if err := d.Open(); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus("cancel"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	if d.Root().Open || ui.Focused() != "open" {
		t.Fatal("footer close button failed modal lifecycle")
	}
}

func TestDrawerDragSnapsCancelsAndDismisses(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	d, err := ui.AddDrawer(DrawerOptions{ID: "drawer", Open: true})
	if err != nil {
		t.Fatal(err)
	}
	startDrag := func() (float64, float64) {
		b, _ := ui.Bounds(d.HandleID)
		x, y := b.X+b.W/2, b.Y+b.H/2
		ui.PointerDown(x, y)
		if !d.dragging {
			t.Fatal("handle did not begin drag")
		}
		return x, y
	}
	x, y := startDrag()
	ui.PointerMove(x, y-180)
	if d.Root().Bounds.H != 480 {
		t.Fatalf("drag extent=%g, want 480", d.Root().Bounds.H)
	}
	ui.PointerUp(x, y-180)
	if d.SnapPoint() != 1 || d.Root().Bounds.H != 510 || d.dragging || ui.captured != "" {
		t.Fatal("drag did not settle to nearest snap and release capture")
	}
	x, y = startDrag()
	ui.PointerMove(x, y+120)
	ui.CancelPointer()
	ui.Update(time.Second)
	if d.dragging || d.Root().Bounds.H != 510 {
		t.Fatal("cancelled drag left a transient extent")
	}
	x, y = startDrag()
	ui.PointerMove(x, y+450)
	ui.PointerUp(x, y+450)
	if d.Root().Open || d.dragging {
		t.Fatal("drag below dismissal threshold stayed open")
	}
	if err := d.Open(); err != nil {
		t.Fatal(err)
	}
	if d.Root().Bounds.H != 510 {
		t.Fatal("reopen retained dismissed partial extent")
	}
}

func TestDrawerResponsiveSidesAndIndependentScrolling(t *testing.T) {
	for _, side := range []SheetSide{SheetBottom, SheetTop, SheetLeft, SheetRight} {
		t.Run(string(side), func(t *testing.T) {
			ui, _, _ := drawerTestUI(t)
			children := make([]Element, 12)
			for i := range children {
				children[i] = idText(string(rune('a'+i)), "Scrollable row").Height(Px(40)).NoShrink()
			}
			d, err := ui.AddDrawer(DrawerOptions{ID: "drawer", Side: side, Open: true, Content: children,
				Footer: []Element{idButton("done", "Done").CloseTarget("drawer")}})
			if err != nil {
				t.Fatal(err)
			}
			if err := ui.Layout(Rect{11, 7, 280, 420}); err != nil {
				t.Fatal(err)
			}
			b := d.Root().Bounds
			if b.X < 11 || b.Y < 7 || b.X+b.W > 291 || b.Y+b.H > 427 {
				t.Fatalf("drawer escaped narrow viewport: %+v", b)
			}
			if d.vertical() && b.W != 280 || !d.vertical() && b.H != 420 {
				t.Fatalf("drawer not attached across viewport: %+v", b)
			}
			view, _ := ui.Bounds(d.ContentID)
			footerBefore, _ := ui.Bounds(d.FooterID)
			ui.Wheel(view.X+view.W/2, view.Y+view.H/2, 0, 100)
			for range 120 {
				ui.StepScroll(1.0 / 120)
			}
			if d.content.ScrollY <= 0 {
				t.Fatalf("drawer content did not scroll: view=%+v body=%+v", view, d.body.Bounds)
			}
			footerAfter, _ := ui.Bounds(d.FooterID)
			if footerAfter != footerBefore {
				t.Fatal("footer scrolled with content")
			}
			ui.PointerDown(view.X+view.W/2, view.Y+view.H/2)
			ui.PointerMove(view.X+view.W/2, view.Y+view.H/2-50)
			ui.PointerUp(view.X+view.W/2, view.Y+view.H/2-50)
			if d.SnapPoint() != 0 || d.dragging {
				t.Fatal("body pointer gesture moved drawer")
			}
			if err := ui.Focus(d.HandleID); err != nil {
				t.Fatal(err)
			}
			expand := map[SheetSide]Key{SheetBottom: KeyUp, SheetTop: KeyDown, SheetLeft: KeyRight, SheetRight: KeyLeft}[side]
			ui.KeyDown(expand, false)
			if d.SnapPoint() != 1 {
				t.Fatal("directional keyboard expansion failed")
			}
		})
	}
}

func TestDrawerAnimationUsesExplicitUIClockAndGPUPrimitives(t *testing.T) {
	ui, r, g := drawerTestUI(t)
	d, err := ui.AddDrawer(DrawerOptions{ID: "drawer", Open: true, AnimationDuration: 200 * time.Millisecond, Title: "Native drawer",
		Description: "Content and handle are retained widgets.", Content: []Element{idInput("real-input").Value("Editable")}})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetSnapPoint(1); err != nil {
		t.Fatal(err)
	}
	if d.Root().Bounds.H != 300 {
		t.Fatal("animation advanced without UI clock")
	}
	if !ui.Update(100 * time.Millisecond) {
		t.Fatal("animation did not request repaint")
	}
	if d.Root().Bounds.H <= 300 || d.Root().Bounds.H >= 510 {
		t.Fatalf("intermediate extent=%g", d.Root().Bounds.H)
	}
	ui.Update(200 * time.Millisecond)
	if d.Root().Bounds.H != 510 || d.animating {
		t.Fatal("animation did not settle at bounded duration")
	}
	ui.Draw(r)
	assertOnlyGPUStorage(t, r)
	if g.bitmaps != 0 || g.fills == 0 || g.texts == 0 {
		t.Fatal("drawer did not use native shape and text dispatch")
	}
	if err := ui.Remove("drawer"); err != nil {
		t.Fatal(err)
	}
	if err := d.SetSnapPoint(0); err == nil {
		t.Fatal("removed drawer controller still mutates UI")
	}
}

func TestDrawerTypedCallbacks(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	var openings []bool
	var snaps []DrawerSnap
	d, err := ui.AddDrawer(DrawerOptions{ID: "drawer", OnOpenChange: func(open bool) { openings = append(openings, open) }, OnSnapChange: func(snap DrawerSnap) { snaps = append(snaps, snap) }})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Open(); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyUp, false)
	ui.KeyDown(KeyEscape, false)
	if !d.Root().Open || ui.tooltipOwner() != nil {
		t.Fatal("Escape should dismiss the handle's tooltip before the drawer")
	}
	ui.KeyDown(KeyEscape, false)
	if len(openings) != 2 || !openings[0] || openings[1] || len(snaps) != 1 || snaps[0].Index != 1 || snaps[0].Fraction != .85 || snaps[0].Extent != 510 {
		t.Fatalf("typed callbacks: open=%v snap=%v", openings, snaps)
	}
}
