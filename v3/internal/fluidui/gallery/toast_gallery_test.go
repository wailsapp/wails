package gallery

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"testing"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestToastCatalogActionDrawsNotificationInsideViewport(t *testing.T) {
	g := &labelGPU{recordingGPU: recordingGPU{width: 1200, height: 800, scale: 1, opacity: 1}}
	r, err := NewGPURenderer(uihost.Key{}, 1200, 800, 1, NeutralDark(), g)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	catalog, err := NewComponentCatalog(NeutralDark())
	if err != nil {
		t.Fatal(err)
	}
	if err := catalog.Select("toast"); err != nil {
		t.Fatal(err)
	}
	app := catalog.UI
	app.MeasureWidget = r.MeasureWidget
	if err := app.Layout(Rect{0, 0, 1200, 800}); err != nil {
		t.Fatal(err)
	}
	if err := app.Focus("demo-toast"); err != nil {
		t.Fatal(err)
	}
	app.KeyDown(KeyEnter, false)
	if len(catalog.toaster.State()) != 1 {
		t.Fatal("catalogue action did not queue a toast")
	}
	app.Draw(r)
	state := catalog.toaster.State()[0]
	b, ok := app.Bounds(state.ID)
	if !ok || !state.Visible || b.W < 100 || b.H < 60 || b.X < 0 || b.Y < 0 || b.X+b.W > 1200 || b.Y+b.H > 800 {
		t.Fatalf("catalog toast not inside viewport: state=%+v bounds=%+v root=%+v", state, b, catalog.toaster.Root().Bounds)
	}
	found := false
	for _, label := range g.labels {
		found = found || label == "Changes saved"
	}
	if !found {
		t.Fatal("catalogue notification text did not reach native renderer")
	}
}
