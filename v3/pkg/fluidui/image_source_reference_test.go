//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package fluidui

import (
	"fmt"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
)

func TestAFailedImageShowsThePlaceholderAndIsReportedOnce(t *testing.T) {
	loader := newGatedLoader()
	loader.fail["missing.png"] = true
	loader.release("missing.png")
	var failures []string
	view := NewUI()
	view.Viewport = Rect{W: 800, H: 600}
	view.SetImageLoader(loader.load)
	view.OnActionError = func(failure *ActionError) bool {
		failures = append(failures, failure.Error())
		return true
	}
	held := pictureOf(3)
	if err := view.AddTree(FlexColumn("page",
		NewImage("a", ImageProps{Image: held, Source: "missing.png"}).Size(200, 120),
		NewImage("b", ImageProps{Source: "missing.png"}).Size(200, 120),
	)); err != nil {
		t.Fatal(err)
	}
	settleImages(t, view, func() bool { return loader.count("missing.png") == 1 && !view.ImagesBusy(uihost.Key{}) })
	for range 10 {
		view.Flush()
	}
	if view.byID["a"].Image != nil {
		t.Fatal("a picture that failed to load is still showing what it held")
	}
	if len(failures) != 1 || !strings.Contains(failures[0], "missing.png") {
		t.Fatalf("failures: %q", failures)
	}
	// Another image of the same source later is not another report, or another load.
	if err := view.AddTree(NewImage("c", ImageProps{Source: "missing.png"}).Size(20, 20)); err != nil {
		t.Fatal(err)
	}
	view.Flush()
	if len(failures) != 1 || loader.count("missing.png") != 1 {
		t.Fatalf("failures %q, loads %d", failures, loader.count("missing.png"))
	}

	renderer, err := NewRenderer(200, 120, 1, NeutralLight())
	if err != nil {
		t.Skip("no CPU renderer:", err)
	}
	defer renderer.Close()
	renderer.Clear()
	box := Rect{W: 200, H: 120}
	view.byID["b"].Bounds = box
	view.drawControl(renderer, view.byID["b"])
	muted := renderer.Theme.Muted
	if got := color.NRGBAModel.Convert(renderer.Image().At(10, 60)).(color.NRGBA); !near(got, muted) {
		t.Fatalf("the placeholder's panel is %v, not the muted %v", got, muted)
	}
}

type pictureRow struct{ ID, Picture string }

func TestRowsLoadTheirPicturesWithoutHoldingTheList(t *testing.T) {
	loader := newGatedLoader()
	loader.uiGoID = goroutineID()
	rows := make([]pictureRow, 2000)
	for i := range rows {
		rows[i] = pictureRow{ID: fmt.Sprint(i), Picture: fmt.Sprintf("p%d.png", i%7)}
	}
	property := NewProperty(rows)
	list := List("pictures", property, func(row pictureRow) Element {
		return FlexRow("row", NewImage("thumb", ImageProps{Source: row.Picture}).Size(32, 32), Text("name", row.ID)).Height(Px(40))
	}).Key(func(row pictureRow) string { return row.ID })
	view := imageView(t, loader.load, list.Element)
	renderer, err := NewRenderer(800, 600, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	defer renderer.Close()
	view.MeasureWidget = renderer.MeasureWidget
	start := time.Now()
	for range 3 {
		view.Flush()
		if err := view.Layout(view.Viewport); err != nil {
			t.Fatal(err)
		}
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("laying out the list took %v while its pictures were held", elapsed)
	}
	thumbs := func() []*Widget {
		var found []*Widget
		for _, w := range view.widgets {
			if w.Kind == ImageKind && w.ImageSource != "" && view.visible(w) {
				found = append(found, w)
			}
		}
		return found
	}
	if len(thumbs()) == 0 || len(thumbs()) > 100 {
		t.Fatalf("%d thumbnails exist for the rows in view", len(thumbs()))
	}
	for i := range 7 {
		loader.release(fmt.Sprintf("p%d.png", i))
	}
	settleImages(t, view, func() bool {
		return !slices.ContainsFunc(thumbs(), func(w *Widget) bool { return w.Image == nil })
	})
	for i := range 7 {
		if n := loader.count(fmt.Sprintf("p%d.png", i)); n > 1 {
			t.Fatalf("p%d.png was loaded %d times", i, n)
		}
	}
	if loader.onUI {
		t.Fatal("a row's picture was decoded on the UI thread")
	}

	// A row whose picture changes keeps the old one until the new one is ready.
	first := rows[0]
	thumb := slices.IndexFunc(thumbs(), func(w *Widget) bool { return w.ImageSource == first.Picture })
	if thumb < 0 {
		t.Fatal("no thumbnail shows the first row")
	}
	widget := thumbs()[thumb]
	shown := widget.Image
	next := slices.Clone(rows)
	next[0].Picture = "fresh.png"
	property.Set(next)
	for range 3 {
		view.Flush()
		if err := view.Layout(view.Viewport); err != nil {
			t.Fatal(err)
		}
	}
	held := slices.IndexFunc(thumbs(), func(w *Widget) bool { return w.ImageSource == "fresh.png" })
	if held < 0 || thumbs()[held].Image != shown {
		t.Fatal("the row's old picture went before its new one loaded")
	}
	loader.release("fresh.png")
	settleImages(t, view, func() bool {
		i := slices.IndexFunc(thumbs(), func(w *Widget) bool { return w.ImageSource == "fresh.png" })
		return i >= 0 && thumbs()[i].Image != shown && thumbs()[i].Image != nil
	})
}
