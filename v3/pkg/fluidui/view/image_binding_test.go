//go:build !production

package view

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// pngOf is a PNG told apart by its width.
func widePNG(t *testing.T, width int) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, image.NewRGBA(image.Rect(0, 0, width, 3))); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// pictureFiles holds a view beside three pictures, 10, 20 and 30 wide, with one more
// outside its folder.
func pictureFiles(t *testing.T, nodes ...string) fstest.MapFS {
	t.Helper()
	return fstest.MapFS{
		"views/a.view.json":     {Data: []byte(wrap(nodes...))},
		"views/pics/ten.png":    {Data: widePNG(t, 10)},
		"views/pics/twenty.png": {Data: widePNG(t, 20)},
		"views/pics/thirty.png": {Data: widePNG(t, 30)},
		"outside.png":           {Data: widePNG(t, 40)},
	}
}

func widthOf(w *fluidui.Widget) int {
	if w == nil {
		return -1
	}
	width, _ := w.Image.Size()
	return width
}

// until updates the window as frames would, until done holds.
// errorLog collects a view's errors, which arrive off the UI thread.
type errorLog struct {
	mu   sync.Mutex
	errs []error
}

func (l *errorLog) add(err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.errs = append(l.errs, err)
}

func (l *errorLog) all() []error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.errs)
}

func until(t *testing.T, native *window.View, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		native.Update()
		if done() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("timed out")
}

func idle(t *testing.T, native *window.View) {
	t.Helper()
	until(t, native, func() bool { return !native.UI.ImagesBusy(uihost.Key{}) })
	native.Update()
}

const boundPhoto = `{"id": "photo", "type": "image", "props": {"src": "pics/ten.png", "alt": "Photo"},
  "style": {"width": "240px", "height": "160px"},
  "bindings": {"src": {"source": "album.photo", "mode": "oneWay"}}}`

func TestABoundImageShowsWhatItsPropertyNames(t *testing.T) {
	photo := fluidui.NewProperty("")
	bindings := NewBindings()
	Bind(bindings, "album.photo", photo)
	view, err := LoadView(pictureFiles(t, boundPhoto), "views/a.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	var failures errorLog
	view.onError = failures.add
	native := mountedView(t, view)
	layOut(t, native)
	widget, _ := native.UI.Lookup(viewdoc.WidgetID("photo"))
	// Empty, it shows the file's own picture, as a bound text shows the file's text.
	until(t, native, func() bool { return widthOf(widget) == 10 })
	bounds := widget.Bounds

	photo.Set("pics/twenty.png")
	until(t, native, func() bool {
		if widget.Image == nil {
			t.Fatal("the picture went before the next one had loaded")
		}
		return widthOf(widget) == 20
	})
	layOut(t, native)
	if widget.Bounds != bounds {
		t.Fatalf("a fixed-size image moved from %v to %v", bounds, widget.Bounds)
	}
	photo.Set("pics/thirty.png")
	until(t, native, func() bool { return widthOf(widget) == 30 })
	if errs := failures.all(); len(errs) > 0 {
		t.Fatal(errs)
	}

	// A file that is not there shows the placeholder, and is said once.
	photo.Set("pics/none.png")
	idle(t, native)
	for range 20 {
		native.Update()
	}
	if widget.Image != nil {
		t.Fatal("a missing picture still shows the last one")
	}
	until(t, native, func() bool { return len(failures.all()) > 0 })
	if errs := failures.all(); len(errs) != 1 || !strings.Contains(errs[0].Error(), "pics/none.png") {
		t.Fatalf("failures: %v", errs)
	}
}

type albumPicture struct {
	ID, Title, Picture string
}

func TestARowShowsThePictureItsFieldNames(t *testing.T) {
	rows := fluidui.NewProperty([]albumPicture{{"a", "Ten", "pics/ten.png"}, {"b", "Twenty", "pics/twenty.png"}, {"c", "Missing", "pics/none.png"}})
	bindings := NewBindings()
	BindRows(bindings, "album.pictures", rows)
	list := `{"id": "pictures", "type": "list", "props": {"rowKey": "id"},
	  "bindings": {"rows": {"source": "album.pictures", "mode": "oneWay"}},
	  "children": [{"id": "row", "type": "row", "children": [
	    {"id": "thumb", "type": "image", "props": {"src": "{row.picture}", "alt": "{row.title}"}, "style": {"width": "48px", "height": "48px"}},
	    {"id": "avatar", "type": "avatar", "props": {"src": "{row.picture}", "name": "{row.title}"}},
	    {"id": "title", "type": "text", "props": {"text": "{row.title}"}}]}]}`
	view, err := LoadView(pictureFiles(t, list), "views/a.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	var failures errorLog
	view.onError = failures.add
	native := mountedView(t, view)
	layOut(t, native)
	native.Update()
	layOut(t, native)
	thumb := func(i int) *fluidui.Widget { return rowWidget(native.UI, "pictures", i, "thumb") }
	avatar := func(i int) *fluidui.Widget { return rowWidget(native.UI, "pictures", i, "avatar") }
	until(t, native, func() bool { return widthOf(thumb(0)) == 10 && widthOf(thumb(1)) == 20 && widthOf(avatar(1)) == 20 })
	idle(t, native)
	if thumb(2) == nil || thumb(2).Image != nil || thumb(2).ImageSource != "pics/none.png" {
		t.Fatalf("a row whose picture is missing: %+v", thumb(2))
	}
	if thumb(0).Image != avatar(0).Image {
		t.Fatal("one file was decoded twice")
	}
	until(t, native, func() bool { return len(failures.all()) > 0 })
	if errs := failures.all(); len(errs) != 1 {
		t.Fatalf("a missing picture shown twice was said %d times: %v", len(errs), errs)
	}

	// A row whose picture changes keeps the old one until the new one is in.
	shown := thumb(0)
	next := rows.Get()
	next[0].Picture = "pics/thirty.png"
	rows.Set(append([]albumPicture(nil), next...))
	until(t, native, func() bool {
		if thumb(0).Image == nil {
			t.Fatal("the row's picture went before its next had loaded")
		}
		return widthOf(thumb(0)) == 30
	})
	if thumb(0) != shown {
		t.Fatal("the row was built again rather than changed")
	}
}

func TestAStatShowsItsBoundValueAndChange(t *testing.T) {
	value, delta := fluidui.NewProperty(""), fluidui.NewProperty("")
	bindings := NewBindings()
	Bind(bindings, "sales.revenue", value)
	Bind(bindings, "sales.change", delta)
	stat := `{"id": "revenue", "type": "stat", "props": {"label": "Revenue", "value": "£0"},
	  "bindings": {"value": {"source": "sales.revenue", "mode": "oneWay"}, "delta": {"source": "sales.change", "mode": "oneWay"}}}`
	view, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(stat))}}, "a.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	part := func(name string) *fluidui.Widget {
		w, _ := native.UI.Lookup(viewdoc.WidgetID("revenue") + "::" + name)
		return w
	}
	native.Update()
	if part("value").Text != "£0" || part("delta") == nil || part("delta").Text != "" {
		t.Fatalf("before Go has a value: %q, delta %+v", part("value").Text, part("delta"))
	}
	layOut(t, native)
	height := part("delta").Bounds.H
	value.Set("£53,840")
	delta.Set("+12% on last week")
	native.Update()
	if part("value").Text != "£53,840" || part("delta").Text != "+12% on last week" {
		t.Fatalf("shows %q and %q", part("value").Text, part("delta").Text)
	}
	layOut(t, native)
	if part("delta").Bounds.H != height {
		t.Fatal("the change moved the stat as it filled")
	}
}

// A bound picture follows the rules a picture in the file does: a file the view's
// folder names in the files the application gave it, or data, and nothing outside
// those files or over the network.
func TestABoundPictureLoadsByTheRulesOfAStaticOne(t *testing.T) {
	inline := "data:image/png;base64," + base64.StdEncoding.EncodeToString(widePNG(t, 7))
	for _, source := range []string{"pics/ten.png", "../outside.png", "/outside.png", "http://example.com/a.png",
		"https://example.com/a.png", "file:///etc/hosts", "//example.com/a.png", inline, "javascript:alert(1)"} {
		t.Run(source, func(t *testing.T) {
			// What the file's own picture does.
			static := fmt.Sprintf(`{"id": "photo", "type": "image", "props": {"src": %q}, "style": {"width": "40px", "height": "40px"}}`, source)
			staticView, err := LoadView(pictureFiles(t, static), "views/a.view.json", NewBindings())
			staticLoads := err == nil
			var staticWidth int
			if staticLoads {
				native := mountedView(t, staticView)
				w, _ := native.UI.Lookup(viewdoc.WidgetID("photo"))
				staticWidth = widthOf(w)
				staticLoads = staticWidth > 0
			}
			// What a bound one does.
			photo := fluidui.NewProperty(source)
			bindings := NewBindings()
			Bind(bindings, "album.photo", photo)
			bound := strings.Replace(boundPhoto, `"src": "pics/ten.png", `, "", 1)
			view, err := LoadView(pictureFiles(t, bound), "views/a.view.json", bindings)
			if err != nil {
				t.Fatal(err)
			}
			view.onError = func(error) {}
			native := mountedView(t, view)
			idle(t, native)
			w, _ := native.UI.Lookup(viewdoc.WidgetID("photo"))
			boundWidth := widthOf(w)
			if (boundWidth > 0) != staticLoads || staticLoads && boundWidth != staticWidth {
				t.Fatalf("a static picture loads %v (%d wide), a bound one %d wide", staticLoads, staticWidth, boundWidth)
			}
		})
	}
}

func TestOnlyAPictureBindsSrc(t *testing.T) {
	bindings := NewBindings()
	Bind(bindings, "album.photo", fluidui.NewProperty(""))
	Bind(bindings, "album.shown", fluidui.NewProperty(false))
	for _, node := range []string{
		`{"id": "words", "type": "text", "bindings": {"src": {"source": "album.photo", "mode": "oneWay"}}}`,
		`{"id": "photo", "type": "image", "bindings": {"src": {"source": "album.shown", "mode": "oneWay"}}}`,
		`{"id": "photo", "type": "image", "bindings": {"src": {"source": "album.photo", "mode": "twoWay"}}}`,
	} {
		if _, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(node))}}, "a.view.json", bindings); err == nil {
			t.Errorf("loaded %s", node)
		}
	}
}

// A tool with only the manifest stands in for a row's fields with their names, which
// are no files: its pictures show the placeholder and nothing is reported.
func TestAStandInRowsPictureIsQuiet(t *testing.T) {
	bindings, err := ManifestBindings([]byte(`{"version": 1, "properties": [
	  {"name": "album.pictures", "type": "[]Picture", "fields": [{"name": "id", "type": "string"}, {"name": "picture", "type": "string"}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	list := `{"id": "pictures", "type": "list", "props": {"rowKey": "id"},
	  "bindings": {"rows": {"source": "album.pictures", "mode": "oneWay"}},
	  "children": [{"id": "thumb", "type": "image", "props": {"src": "{row.picture}"}, "style": {"width": "48px", "height": "48px"}}]}`
	view, err := LoadView(pictureFiles(t, list), "views/a.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	var failures errorLog
	view.onError = failures.add
	native := mountedView(t, view)
	layOut(t, native)
	native.Update()
	layOut(t, native)
	idle(t, native)
	if thumb := rowWidget(native.UI, "pictures", 0, "thumb"); thumb == nil || thumb.ImageSource != "" {
		t.Fatalf("a stand-in row's picture: %+v", thumb)
	}
	if errs := failures.all(); len(errs) != 0 {
		t.Fatal(errs)
	}
}
