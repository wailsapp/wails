package constructor

import (
	"fmt"
	"image"
	"image/color"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/measure"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// inPlaceEditor opens a page of three cards of mixed content and one of every kind of
// component, saved to a file as a project on disk is, built again once it has its
// path, as it is from then on. The cards' components have names of their own, as
// components added in the editor have.
func inPlaceEditor(t *testing.T) *Editor {
	t.Helper()
	e := perfEditor(t, 1, 60)
	root := e.Document.CurrentWindow().Root.ID
	e.Document.CurrentWindow().Root.Walk(func(n *viewdoc.Node) bool {
		n.Name = strings.ReplaceAll(n.ID, "_", " ")
		return true
	})
	for _, kind := range viewdoc.ComponentTypes() {
		_, _ = e.Document.Add(root, -1, kind) // what the page can't hold is left out
	}
	e.sceneDirty = true
	perfSettle(e)
	e.sceneDirty = true
	perfSettle(e)
	return e
}

// canvasShot is the canvas's widgets and hits, by ID, and what the editor draws over it.
type canvasShot struct {
	widgets map[string]*fluidui.Widget
	hits    []string
	drawn   []string // what the editor drew over the canvas, call by call
}

func shootCanvas(t *testing.T, e *Editor) canvasShot {
	t.Helper()
	shot := canvasShot{widgets: map[string]*fluidui.Widget{}}
	for id := range e.canvasNodes {
		w, ok := e.UI.Lookup(id)
		if !ok {
			t.Fatalf("%s is not on the canvas", id)
		}
		shot.widgets[id] = w
	}
	for _, hit := range e.hits {
		shot.hits = append(shot.hits, fmt.Sprint(hit.ID, hit.Hidden, hit.Bounds))
	}
	shot.hits = append(shot.hits, e.overlays...)
	calls := []string{}
	backend, err := measure.New[fluidui.Rect, fluidui.FontFamily, fluidui.Direction](1440, 900)
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 1440, 900, 1, fluidui.NeutralLight(), drawLog{backend, &calls})
	if err != nil {
		t.Fatal(err)
	}
	e.UI.Draw(r)
	shot.drawn = calls
	return shot
}

// drawLog is a backend that measures as the renderer tests use does, and keeps what is
// drawn with it, in its layers too. A clock on the chrome is left out: it moves on
// between two pictures.
type drawLog struct {
	*measure.Backend[fluidui.Rect, fluidui.FontFamily, fluidui.Direction]
	calls *[]string
}

var clockText = regexp.MustCompile(`^\d\d:\d\d(:\d\d)?$`)

func (d drawLog) note(call ...any) { *d.calls = append(*d.calls, fmt.Sprint(call...)) }

func (d drawLog) NewLayer(width, height int) (uihost.Backend[fluidui.Rect], error) {
	layer, err := d.Backend.NewLayer(width, height)
	if inner, ok := layer.(*measure.Backend[fluidui.Rect, fluidui.FontFamily, fluidui.Direction]); ok && err == nil {
		d.note("layer ", width, height)
		return drawLog{inner, d.calls}, nil
	}
	return layer, err
}

func (d drawLog) DrawLayer(layer uihost.Backend[fluidui.Rect], to, from fluidui.Rect) error {
	d.note("draw layer ", to, from)
	if inner, ok := layer.(drawLog); ok {
		layer = inner.Backend
	}
	return d.Backend.DrawLayer(layer, to, from)
}

func (d drawLog) Fill(r fluidui.Rect, radius float64, c color.Color) {
	d.note("fill ", r, radius, c)
	d.Backend.Fill(r, radius, c)
}
func (d drawLog) Border(r fluidui.Rect, radius, width float64, c color.Color) {
	d.note("border ", r, radius, width, c)
	d.Backend.Border(r, radius, width, c)
}
func (d drawLog) Text(r fluidui.Rect, text string, size float64, weight int, c color.Color, centred bool, spacing float64) {
	if clockText.MatchString(text) {
		text = "(a time)"
	}
	d.note("text ", r, text, size, weight, c, centred, spacing)
	d.Backend.Text(r, text, size, weight, c, centred, spacing)
}
func (d drawLog) Line(points [][2]float64, width float64, c color.Color) {
	d.note("line ", points, width, c)
	d.Backend.Line(points, width, c)
}
func (d drawLog) Polygon(points [][2]float64, c color.Color) {
	d.note("polygon ", points, c)
	d.Backend.Polygon(points, c)
}
func (d drawLog) Shadow(r fluidui.Rect, radius, blur float64, c color.Color) {
	d.note("shadow ", r, radius, blur, c)
	d.Backend.Shadow(r, radius, blur, c)
}
func (d drawLog) Bitmap(img *image.RGBA, to, from fluidui.Rect) {
	d.note("bitmap ", img.Bounds(), to, from)
	d.Backend.Bitmap(img, to, from)
}
func (d drawLog) DrawIcon(r fluidui.Rect, icon lucide.Icon, width float64, ink color.NRGBA) {
	d.note("icon ", r, icon, width, ink)
	d.Backend.DrawIcon(r, icon, width, ink)
}

func firstDifference(a, b []string) int {
	for i := range max(len(a), len(b)) {
		if i >= len(a) || i >= len(b) || a[i] != b[i] {
			return i
		}
	}
	return -1
}

// exportedDiff names the first exported field in which two widgets differ, apart from
// their callbacks, which differ in every build.
func exportedDiff(path string, a, b reflect.Value, depth int) string {
	if depth > 12 {
		return ""
	}
	switch a.Kind() {
	case reflect.Func:
		if a.IsNil() != b.IsNil() {
			return path
		}
	case reflect.Pointer, reflect.Interface:
		if a.IsNil() || b.IsNil() {
			if a.IsNil() != b.IsNil() {
				return path
			}
			return ""
		}
		return exportedDiff(path, a.Elem(), b.Elem(), depth+1)
	case reflect.Struct:
		for i := range a.NumField() {
			if f := a.Type().Field(i); f.IsExported() {
				if d := exportedDiff(path+"."+f.Name, a.Field(i), b.Field(i), depth+1); d != "" {
					return d
				}
			}
		}
	case reflect.Slice, reflect.Array:
		if a.Len() != b.Len() {
			return path
		}
		for i := range a.Len() {
			if d := exportedDiff(fmt.Sprintf("%s[%d]", path, i), a.Index(i), b.Index(i), depth+1); d != "" {
				return d
			}
		}
	case reflect.Map:
		if a.Len() != b.Len() {
			return path
		}
		for _, key := range a.MapKeys() {
			other := b.MapIndex(key)
			if !other.IsValid() {
				return path
			}
			if d := exportedDiff(fmt.Sprintf("%s[%v]", path, key), a.MapIndex(key), other, depth+1); d != "" {
				return d
			}
		}
	default:
		if !reflect.DeepEqual(a.Interface(), b.Interface()) {
			return path
		}
	}
	return ""
}

// inPlaceEdit is a property edit of a component. unseen marks one the draw log can't
// see: it records no skin's surfaces, and a button's variant is one.
type inPlaceEdit struct {
	name   string
	id     string
	edit   func(*viewdoc.Node)
	unseen bool
}

// inPlaceEdits are property edits that change only the widgets of the component edited.
func inPlaceEdits(e *Editor) []inPlaceEdit {
	card := e.Document.CurrentWindow().Root.Children[1]
	row, stats := card.Children[2], card.Children[3]
	return []inPlaceEdit{
		{"a text's text", card.Children[1].ID, func(n *viewdoc.Node) { n.Props["text"] = "A shorter paragraph." }, false},
		{"a heading's text", card.Children[0].ID, func(n *viewdoc.Node) { n.Props["text"] = "A heading long enough to wrap across the card" }, false},
		{"a text's colour", card.Children[1].ID, func(n *viewdoc.Node) { n.Style["color"] = "#b91c1c" }, false},
		{"a card's padding", card.ID, func(n *viewdoc.Node) { n.Style["padding"] = "28px" }, false},
		{"a button's variant", row.Children[0].ID, func(n *viewdoc.Node) { n.Props["variant"] = "secondary" }, true},
		{"a field's label", row.Children[2].ID, func(n *viewdoc.Node) { n.Props["label"] = "Full name" }, false},
		{"a field's placeholder", row.Children[2].ID, func(n *viewdoc.Node) { n.Props["placeholder"] = "Your full name" }, false},
		{"a stat's value", stats.Children[0].ID, func(n *viewdoc.Node) { n.Props["value"] = "1,024" }, false},
		{"a switch's label", row.Children[3].ID, func(n *viewdoc.Node) { n.Props["label"] = "Tell me when it changes" }, false},
	}
}

// A property edit updates the widgets of the component edited in place, and leaves
// every other widget of the canvas, and its hits, as they were.
func TestAPropertyEditUpdatesTheCanvasInPlace(t *testing.T) {
	skipSlow(t)
	e := inPlaceEditor(t)
	for _, edit := range inPlaceEdits(e) {
		t.Run(edit.name, func(t *testing.T) {
			before := shootCanvas(t, e)
			hits := slices.Clone(e.hits)
			if err := e.Document.Update(edit.id, edit.name, edit.edit); err != nil {
				t.Fatal(err)
			}
			e.Tick()
			if why := e.canvasBuilt.whole; why != "" {
				t.Fatalf("the canvas was built whole: %s", why)
			}
			after := shootCanvas(t, e)
			for id, w := range after.widgets {
				if before.widgets[id] != w {
					t.Fatalf("%s is a new widget", id)
				}
			}
			for i, hit := range e.hits {
				if hit != hits[i] {
					t.Fatalf("hit %s was laid again", hit.ID)
				}
			}
			if !edit.unseen && slices.Equal(before.drawn, after.drawn) {
				t.Fatal("the editor draws no change")
			}
		})
	}
}

// A canvas updated in place is the canvas a whole build makes: the same widgets, the
// same hits and the same picture, edit after edit.
func TestACanvasUpdatedInPlaceIsTheOneAWholeBuildMakes(t *testing.T) {
	skipSlow(t)
	e := inPlaceEditor(t)
	for _, edit := range inPlaceEdits(e) {
		t.Run(edit.name, func(t *testing.T) {
			if err := e.Document.Update(edit.id, edit.name, edit.edit); err != nil {
				t.Fatal(err)
			}
			e.Tick()
			if why := e.canvasBuilt.whole; why != "" {
				t.Fatalf("the canvas was built whole: %s", why)
			}
			inPlace := shootCanvas(t, e)
			rebuildWholeCanvas = true
			t.Cleanup(func() { rebuildWholeCanvas = false })
			e.sceneDirty = true
			e.Tick()
			rebuildWholeCanvas = false
			whole := shootCanvas(t, e)
			if len(inPlace.widgets) != len(whole.widgets) {
				t.Fatalf("%d widgets in place, %d built whole", len(inPlace.widgets), len(whole.widgets))
			}
			for id, w := range whole.widgets {
				if d := exportedDiff(id, reflect.ValueOf(inPlace.widgets[id]).Elem(), reflect.ValueOf(w).Elem(), 0); d != "" {
					t.Fatalf("%s differs", d)
				}
			}
			if !slices.Equal(inPlace.hits, whole.hits) {
				t.Fatalf("the hits differ:\n%v\n%v", inPlace.hits, whole.hits)
			}
			if i := firstDifference(inPlace.drawn, whole.drawn); i >= 0 {
				t.Fatalf("the editor draws the canvas updated in place differently, from call %d:\n%v\nbuilt whole:\n%v", i, inPlace.drawn[max(0, i-2):min(i+3, len(inPlace.drawn))], whole.drawn[max(0, i-2):min(i+3, len(whole.drawn))])
			}
		})
	}
}

// An edit that could reach further than the widgets it changes builds the canvas whole.
func TestAnEditThatReachesFurtherBuildsTheCanvasWhole(t *testing.T) {
	e := inPlaceEditor(t)
	card := e.Document.CurrentWindow().Root.Children[1]
	body, row := card.Children[1], card.Children[2]
	label, err := e.Document.Add(card.ID, -1, "label")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Document.Update(label, "Set For", func(n *viewdoc.Node) { n.Props["for"] = row.Children[2].ID }); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	for _, edit := range []struct {
		name string
		do   func() error
	}{
		{"a property of a select, which sets up its menu", func() error {
			return e.Document.Update(row.Children[4].ID, "Set Label", func(n *viewdoc.Node) { n.Props["label"] = "Category" })
		}},
		{"a component another names", func() error {
			return e.Document.Update(row.Children[2].ID, "Set Label", func(n *viewdoc.Node) { n.Props["label"] = "Your name" })
		}},
		{"a lock", func() error {
			return e.Document.Update(body.ID, "Lock", func(n *viewdoc.Node) { n.Locked = true })
		}},
		{"an added component", func() error {
			_, err := e.Document.Add(card.ID, -1, "text")
			return err
		}},
		{"a property in Preview", func() error {
			e.Preview = true
			return e.Document.Update(card.Children[0].ID, "Set Text", func(n *viewdoc.Node) { n.Props["text"] = "Previewed" })
		}},
	} {
		t.Run(edit.name, func(t *testing.T) {
			if err := edit.do(); err != nil {
				t.Fatal(err)
			}
			e.Tick()
			if e.canvasBuilt == nil || e.canvasBuilt.whole == "" {
				t.Fatal("the canvas was updated in place")
			}
		})
	}
}

// The comparison of two builds of a page sees nothing between two builds of the same
// page, and tells apart a changed text or size.
func TestTwoBuildsOfAPageCompareTheSame(t *testing.T) {
	e := inPlaceEditor(t)
	build := func() []*fluidui.Widget {
		theme := e.canvasTheme()
		defs, _, err := viewdoc.BuildWidgetsWithOptions(e.Document.CurrentWindow(), canvasWindow, e.designOptions(&theme))
		if err != nil {
			t.Fatal(err)
		}
		return defs
	}
	a, b := build(), build()
	for i := range a {
		if !sameValue(reflect.ValueOf(a[i]).Elem(), reflect.ValueOf(b[i]).Elem(), 0) {
			t.Fatalf("%s differs between two builds of the same page", a[i].ID)
		}
	}
	changed := *b[1]
	changed.Text += "!"
	if sameValue(reflect.ValueOf(a[1]).Elem(), reflect.ValueOf(&changed).Elem(), 0) {
		t.Fatal("a changed text compared the same")
	}
	changed = *b[1]
	changed.Bounds.W++
	if sameValue(reflect.ValueOf(a[1]).Elem(), reflect.ValueOf(&changed).Elem(), 0) {
		t.Fatal("a changed size compared the same")
	}
}
