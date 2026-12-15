package fluidui

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
)

// gatedLoader loads a plain picture for each source, holding each load until the
// test lets it through, and counts what it was asked for and where.
type gatedLoader struct {
	mu     sync.Mutex
	calls  map[string]int
	gates  map[string]chan struct{}
	fail   map[string]bool
	onUI   bool
	uiGoID string
}

func newGatedLoader() *gatedLoader {
	return &gatedLoader{calls: map[string]int{}, gates: map[string]chan struct{}{}, fail: map[string]bool{}}
}

func (l *gatedLoader) gate(source string) chan struct{} {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.gates[source] == nil {
		l.gates[source] = make(chan struct{})
	}
	return l.gates[source]
}

func (l *gatedLoader) release(source string) { close(l.gate(source)) }

func (l *gatedLoader) count(source string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.calls[source]
}

func (l *gatedLoader) load(source string) (*Bitmap, error) {
	gate := l.gate(source)
	l.mu.Lock()
	l.calls[source]++
	if goroutineID() == l.uiGoID {
		l.onUI = true
	}
	fail := l.fail[source]
	l.mu.Unlock()
	<-gate
	if fail {
		return nil, errors.New("no such picture")
	}
	return pictureOf(len(source)), nil
}

// pictureOf is a picture told apart by its width.
func pictureOf(width int) *Bitmap {
	pixels := image.NewRGBA(image.Rect(0, 0, width, 4))
	for i := range pixels.Pix {
		pixels.Pix[i] = 0x80
	}
	bitmap, _ := NewBitmap(pixels)
	return bitmap
}

// settle flushes until fn holds, as frames would.
func settleImages(t *testing.T, view *UI, fn func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		view.Flush()
		if fn() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("timed out")
}

func imageView(t *testing.T, loader func(string) (*Bitmap, error), tree Element) *UI {
	t.Helper()
	view := NewUI()
	view.Viewport = Rect{W: 800, H: 600}
	view.SetImageLoader(loader)
	if err := view.AddTree(FlexColumn("page", tree).Size(800, 600)); err != nil {
		t.Fatal(err)
	}
	return view
}

func TestBoundImageKeepsItsPictureUntilTheNextHasLoaded(t *testing.T) {
	loader := newGatedLoader()
	source := NewProperty("a.png")
	view := imageView(t, loader.load, NewImage("photo", ImageProps{Fit: ImageCover}).Size(120, 80).BindImage(source))
	photo := view.byID["photo"]
	if photo.Image != nil || photo.ImageSource != "a.png" {
		t.Fatalf("before loading: image %v, source %q", photo.Image, photo.ImageSource)
	}
	loader.release("a.png")
	settleImages(t, view, func() bool { return photo.Image != nil })
	first := photo.Image
	if width, _ := first.Size(); width != len("a.png") {
		t.Fatalf("shows a picture %d wide", width)
	}
	if err := view.Layout(view.Viewport); err != nil {
		t.Fatal(err)
	}
	bounds := photo.Bounds

	source.Set("bb.png")
	for range 5 {
		view.Flush()
		if photo.Image != first {
			t.Fatal("the old picture went before the new one loaded")
		}
	}
	if err := view.Layout(view.Viewport); err != nil {
		t.Fatal(err)
	}
	if photo.Bounds != bounds {
		t.Fatalf("a fixed-size image moved from %v to %v while loading", bounds, photo.Bounds)
	}
	loader.release("bb.png")
	settleImages(t, view, func() bool { return photo.Image != first })
	if width, _ := photo.Image.Size(); width != len("bb.png") {
		t.Fatalf("shows a picture %d wide after the swap", width)
	}
	if err := view.Layout(view.Viewport); err != nil {
		t.Fatal(err)
	}
	if photo.Bounds != bounds {
		t.Fatalf("a fixed-size image moved from %v to %v", bounds, photo.Bounds)
	}

	// Back to a source already loaded: no load, no wait.
	source.Set("a.png")
	view.Flush()
	if photo.Image != first || loader.count("a.png") != 1 {
		t.Fatalf("a cached picture was not shown at once (%d loads)", loader.count("a.png"))
	}
}

func TestImageSourcesLoadOnceAndOffTheUIThread(t *testing.T) {
	loader := newGatedLoader()
	loader.uiGoID = goroutineID()
	for _, source := range []string{"one.png", "two.png"} {
		loader.release(source)
	}
	view := imageView(t, loader.load, FlexColumn("pictures",
		NewImage("a", ImageProps{Source: "one.png"}),
		NewImage("b", ImageProps{Source: "one.png"}),
		NewAvatar("c", AvatarProps{Fallback: "AL", Source: "two.png"}),
	))
	settleImages(t, view, func() bool {
		return view.byID["a"].Image != nil && view.byID["b"].Image != nil && view.byID["c"].Image != nil
	})
	if view.byID["a"].Image != view.byID["b"].Image {
		t.Fatal("two images of one source hold two pictures")
	}
	if loader.count("one.png") != 1 || loader.count("two.png") != 1 {
		t.Fatalf("loads: %v", loader.calls)
	}
	if loader.onUI {
		t.Fatal("a picture was decoded on the UI thread")
	}
	if view.ImagesBusy(uihost.Key{}) {
		t.Fatal("still busy once everything has loaded")
	}
}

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

func near(a, b color.NRGBA) bool {
	diff := func(x, y uint8) int { return max(int(x)-int(y), int(y)-int(x)) }
	return diff(a.R, b.R) < 6 && diff(a.G, b.G) < 6 && diff(a.B, b.B) < 6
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

// The default loader is what a Markdown view allows: a file under the working
// directory, or data. Nothing outside it, and nothing over the network.
func TestTheDefaultImageLoaderStaysInTheWorkingDirectory(t *testing.T) {
	folder := t.TempDir()
	inside := filepath.Join(folder, "inside")
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	writePNG := func(path string) {
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
			t.Fatal(err)
		}
	}
	writePNG(filepath.Join(inside, "ok.png"))
	writePNG(filepath.Join(folder, "outside.png"))
	t.Chdir(inside)
	if _, err := loadImageSource("ok.png"); err != nil {
		t.Fatalf("a file in the working directory: %v", err)
	}
	for _, source := range []string{"../outside.png", filepath.Join(folder, "outside.png"), "https://example.com/a.png", "javascript:alert(1)", "//host/a.png"} {
		if _, err := loadImageSource(source); err == nil {
			t.Errorf("%s loaded", source)
		}
	}
}

func TestBindImageNeedsAnImageOrAvatar(t *testing.T) {
	view := NewUI()
	err := view.AddTree(Text("words", "hello").BindImage(NewProperty("a.png")))
	if err == nil || !strings.Contains(err.Error(), "cannot bind src") {
		t.Fatalf("binding a text's picture: %v", err)
	}
}

// A tree edit validates in a UI of its own, which loads nothing: the picture loads once
// the widget is in.
func TestAWidgetAddedByATreeEditLoadsItsPicture(t *testing.T) {
	loader := newGatedLoader()
	loader.release("one.png")
	view := NewUI()
	view.SetImageLoader(loader.load)
	if err := view.AddWidgets(&Widget{ID: "photo", Kind: ImageKind, ImageSource: "one.png"}); err != nil {
		t.Fatal(err)
	}
	photo := view.byID["photo"]
	settleImages(t, view, func() bool { return photo.Image != nil })
	if err := view.Replace("photo", &Widget{Kind: ImageKind, ImageSource: "one.png"}); err != nil {
		t.Fatal(err)
	}
	if view.byID["photo"].Image == nil || loader.count("one.png") != 1 {
		t.Fatalf("a replaced image did not show its loaded picture at once (%d loads)", loader.count("one.png"))
	}
}
