package gallery

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"slices"
	"testing"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestGPURendererAllGalleryViewsAvoidNativeRasterPainting(t *testing.T) {
	views := []string{"contextmenu", "combobox", "otp", "inputgroup", "hovercard", "buttongroup", "flex", "controls", "groups", "selection", "scroll", "variety", "content", "command", "sheet", "alertdialog", "structure", "calendar", "media", "overlays", "dialog", "menus"}
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		mode := "light"
		if theme.Dark {
			mode = "dark"
		}
		for _, view := range views {
			t.Run(mode+"/"+view, func(t *testing.T) {
				r, backend := gpuRoutingRenderer(t, 772, 636, 1, theme)
				app, paint, err := GalleryView(view, theme)
				if err != nil {
					t.Fatal(err)
				}
				app.MeasureWidget = r.MeasureWidget
				if err = app.Layout(Rect{W: 772, H: 636}); err != nil {
					t.Fatal(err)
				}
				r.Clear()
				paint(r)
				app.Draw(r)
				assertOnlyGPUStorage(t, r)
				if backend.texts == 0 || backend.fills == 0 {
					t.Fatal("gallery widgets did not reach GPU text and shape operations")
				}
				if view == "media" && backend.bitmaps == 0 {
					t.Fatal("image widgets did not reach GPU bitmap composition")
				}
			})
		}
	}
}

func TestContextMenuGalleryShowsItsSubmenu(t *testing.T) {
	g := &labelGPU{recordingGPU: recordingGPU{width: 772, height: 636, scale: 1, opacity: 1}}
	r, err := NewGPURenderer(uihost.Key{}, 772, 636, 1, NeutralLight(), g)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	app, paint := ContextMenuGallery(NeutralLight())
	app.MeasureWidget = r.MeasureWidget
	if err := app.Layout(Rect{W: 772, H: 636}); err != nil {
		t.Fatal(err)
	}
	paint(r)
	app.Draw(r)
	if !slices.Contains(g.labels, "Save page as…") {
		t.Fatalf("submenu is closed: %q", g.labels)
	}
}

func TestOverlaysGalleryHoversItsTooltip(t *testing.T) {
	g := &labelGPU{recordingGPU: recordingGPU{width: 772, height: 636, scale: 1, opacity: 1}}
	r, err := NewGPURenderer(uihost.Key{}, 772, 636, 1, NeutralLight(), g)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	app, paint, err := GalleryView("overlays", NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	app.MeasureWidget = r.MeasureWidget
	if err := app.Layout(Rect{W: 772, H: 636}); err != nil {
		t.Fatal(err)
	}
	paint(r)
	app.Draw(r)
	if !slices.Contains(g.labels, "Helpful Go hint") {
		t.Fatalf("tooltip is hidden: %q", g.labels)
	}
}
