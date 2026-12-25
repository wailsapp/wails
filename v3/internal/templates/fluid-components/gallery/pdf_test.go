package gallery

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestGalleryPDFMountsOnceWhenScrolledIntoView(t *testing.T) {
	d, err := New(false)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	ui := d.UI
	ui.ReducedMotion = true
	viewport := fluidui.Rect{W: 1440, H: 900}
	step := func() {
		t.Helper()
		if err := ui.Layout(viewport); err != nil {
			t.Fatal(err)
		}
		ui.Update(0)
		ui.Flush()
	}
	step()
	slot := studyWidget(t, d, "catalogue-pdf-slot")
	if _, ok := ui.Lookup("catalogue-pdf"); ok || slot.OnStepPending() {
		t.Fatal("offscreen PDF started work")
	}
	show := func(id string) {
		t.Helper()
		if err := d.ShowGallerySection(id); err != nil {
			t.Fatal(err)
		}
		step()
	}
	show("pdf")
	viewer := studyWidget(t, d, "catalogue-pdf")
	for deadline := time.Now().Add(10 * time.Second); viewer.OnStepPending(); {
		if time.Now().After(deadline) {
			t.Fatal("visible PDF failed to settle")
		}
		step()
		time.Sleep(time.Millisecond)
	}
	step()
	if viewer.Bounds.W <= 0 || viewer.Bounds.H <= 0 || viewer.Bounds.H != slot.Bounds.H {
		t.Fatalf("viewer %v in slot %v", viewer.Bounds, slot.Bounds)
	}
	show("dash-top")
	show("pdf")
	if studyWidget(t, d, "catalogue-pdf") != viewer {
		t.Fatal("navigation remounted the PDF")
	}
}
