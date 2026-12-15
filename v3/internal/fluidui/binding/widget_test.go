package binding

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/reactive"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestTextBindingInvalidationAndReplacement(t *testing.T) {
	s := reactive.New()
	defer s.Dispose()
	view := fluidui.NewUI()
	if err := view.Add(&fluidui.Widget{ID: "label", Kind: fluidui.TextKind, Text: "initial"}); err != nil {
		t.Fatal(err)
	}
	x := reactive.NewSignal(s, "initial")
	invalidations := 0
	bound, err := Text(s, view, "label", func() { invalidations++ }, x.Get)
	if err != nil {
		t.Fatal(err)
	}
	x.Set("changed")
	x.Set("final")
	s.Flush()
	w, _ := view.Lookup("label")
	if w.Text != "final" || invalidations != 1 {
		t.Fatalf("%s %d", w.Text, invalidations)
	}
	if err := view.Replace("label", &fluidui.Widget{ID: "label", Kind: fluidui.TextKind, Text: "replacement"}); err != nil {
		t.Fatal(err)
	}
	if !bound.Closed() {
		t.Fatal("replacement did not dispose binding")
	}
	x.Set("stale")
	s.Flush()
	w, _ = view.Lookup("label")
	if w.Text != "replacement" || invalidations != 1 {
		t.Fatal("old binding reached replacement")
	}
}

func TestRemovedSubtreeDisposesAndCancelsPendingBindings(t *testing.T) {
	s := reactive.New()
	defer s.Dispose()
	view := fluidui.NewUI()
	if err := view.AddWidgets(&fluidui.Widget{ID: "root", Kind: fluidui.FlexKind}, &fluidui.Widget{ID: "label", Parent: "root", Kind: fluidui.TextKind}); err != nil {
		t.Fatal(err)
	}
	x := reactive.NewSignal(s, "")
	bound, err := Text(s, view, "label", func() { t.Fatal("queued binding ran after removal") }, x.Get)
	if err != nil {
		t.Fatal(err)
	}
	x.Set("queued")
	if err := view.Remove("root"); err != nil {
		t.Fatal(err)
	}
	s.Flush()
	if !bound.Closed() {
		t.Fatal("binding retained by removed child")
	}
}
