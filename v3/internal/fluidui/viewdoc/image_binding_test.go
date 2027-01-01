package viewdoc

import (
	"encoding/json"
	"errors"
	"image"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestPicturesAndStatsCanBeBound(t *testing.T) {
	names := func(nodeType string) []string {
		var found []string
		for _, target := range BindingTargetsFor(nodeType) {
			if target.Kind == KindString && !target.TwoWay {
				found = append(found, target.Name)
			}
		}
		return found
	}
	for nodeType, want := range map[string][]string{"image": {"src"}, "avatar": {"src"}, "stat": {"value", "delta"}} {
		for _, name := range want {
			if !slices.Contains(names(nodeType), name) {
				t.Errorf("a %s cannot bind %s one way: %v", nodeType, name, names(nodeType))
			}
		}
	}
	if slices.Contains(names("text"), "src") {
		t.Error("a text binds a picture")
	}
}

// countingResolver says which sources it was asked for.
func countingResolver(asked *[]string) func(string) (*fluidui.Bitmap, error) {
	return func(source string) (*fluidui.Bitmap, error) {
		*asked = append(*asked, source)
		if source != "pics/real.png" {
			return nil, errors.New("no such file")
		}
		return pictureForTest(), nil
	}
}

func pictureForTest() *fluidui.Bitmap {
	bitmap, _ := fluidui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 3)))
	return bitmap
}

func pictureWindow(nodes ...*Node) *Window {
	return &Window{Width: 600, Height: 400, Root: &Node{ID: "page", Type: "page", Children: nodes}}
}

func findWidget(widgets []*fluidui.Widget, id string) *fluidui.Widget {
	i := slices.IndexFunc(widgets, func(w *fluidui.Widget) bool { return w.ID == id })
	if i < 0 {
		return nil
	}
	return widgets[i]
}

// A running view's bound picture is a source for the UI to load off its thread; the
// compile neither decodes it nor waits for it.
func TestABoundPictureCompilesToASource(t *testing.T) {
	var asked []string
	photo := &Node{ID: "photo", Type: "image", Props: map[string]any{"src": "pics/real.png", "alt": "A photo"},
		Extra: map[string]json.RawMessage{}}
	photo.Extra["bindings"] = json.RawMessage(`{"src": {"source": "album.photo", "mode": "oneWay"}}`)
	theme := fluidui.NeutralLight()
	widgets, issues, err := BuildWidgetsWithOptions(pictureWindow(photo), "", RenderOptions{Theme: &theme, UI: fluidui.NewUI(), ResolveImage: countingResolver(&asked)})
	if err != nil || len(issues) != 0 {
		t.Fatal(err, issues)
	}
	w := findWidget(widgets, WidgetID("photo"))
	if w == nil || w.Kind != fluidui.ImageKind || w.ImageSource != "pics/real.png" || w.Image != nil || w.Text != "A photo" {
		t.Fatalf("compiled to %+v", w)
	}
	if w.Flex.Height != fluidui.Px(160) {
		t.Fatalf("a bound picture with no height of its own is %v high", w.Flex.Height)
	}
	if len(asked) != 0 {
		t.Fatalf("the compile loaded %v", asked)
	}

	// On the canvas it is the file's own picture, loaded at once.
	widgets, _, err = BuildWidgetsWithOptions(pictureWindow(photo), "", RenderOptions{Design: true, Theme: &theme, UI: fluidui.NewUI(), ResolveImage: countingResolver(&asked)})
	if err != nil {
		t.Fatal(err)
	}
	if w := findWidget(widgets, WidgetID("photo")); w == nil || w.Image == nil {
		t.Fatal("the canvas does not show a bound image's own picture")
	}
}

// A running list's rows load their pictures off the UI thread, as they come into view.
func TestARowsPictureIsASource(t *testing.T) {
	var asked []string
	template := &Node{ID: "row", Type: "row", Children: []*Node{
		{ID: "thumb", Type: "image", Props: map[string]any{"src": "{row.picture}"}},
		{ID: "face", Type: "avatar", Props: map[string]any{"src": "{row.picture}", "name": "{row.title}"}},
	}}
	theme := fluidui.NeutralLight()
	row, _, err := CompileRow(template, func(name string) (string, bool) {
		return map[string]string{"picture": "pics/real.png", "title": "Ada"}[name], true
	},
		RenderOptions{Theme: &theme, UI: fluidui.NewUI(), ResolveImage: countingResolver(&asked)})
	if err != nil {
		t.Fatal(err)
	}
	thumb, face := row.Control("thumb").Widget, row.Control("face").Widget
	if thumb.ImageSource != "pics/real.png" || thumb.Image != nil || face.ImageSource != "pics/real.png" || face.Image != nil {
		t.Fatalf("thumb %q %v, face %q %v", thumb.ImageSource, thumb.Image, face.ImageSource, face.Image)
	}
	if len(asked) != 0 {
		t.Fatalf("a row loaded %v as it was made", asked)
	}
}

// The canvas's sample rows stand in for fields with their names, which are no files:
// that is nothing to report. A sample that names a real file shows it.
func TestSampleRowsShowPicturesQuietly(t *testing.T) {
	var asked []string
	list := &Node{ID: "pictures", Type: "list", Props: map[string]any{"sampleRows": []any{map[string]any{"picture": "pics/real.png"}, map[string]any{}}},
		Children: []*Node{{ID: "row", Type: "row", Children: []*Node{{ID: "thumb", Type: "image", Props: map[string]any{"src": "{row.picture}"}}}}}}
	theme := fluidui.NeutralLight()
	widgets, issues, err := BuildWidgetsWithOptions(pictureWindow(list), "", RenderOptions{Design: true, Theme: &theme, UI: fluidui.NewUI(), ResolveImage: countingResolver(&asked)})
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 0 {
		t.Fatalf("stand-ins were reported: %v", issues)
	}
	if w := findWidget(widgets, WidgetID("thumb")); w == nil || w.Image == nil {
		t.Fatal("a sample row naming a real file shows no picture")
	}
	if !slices.Contains(asked, "Picture 2") {
		t.Fatalf("the stand-ins were not tried: %v", asked)
	}

	// A wrong file outside a row is still reported.
	broken := &Node{ID: "photo", Type: "image", Props: map[string]any{"src": "pics/none.png"}}
	_, issues, _ = BuildWidgetsWithOptions(pictureWindow(broken), "", RenderOptions{Design: true, Theme: &theme, UI: fluidui.NewUI(), ResolveImage: countingResolver(&asked)})
	if len(issues) != 1 || issues[0].Property != "src" {
		t.Fatalf("a missing file: %v", issues)
	}
}

func TestABoundChangeHasItsLineWhileEmpty(t *testing.T) {
	stat := &Node{ID: "sales", Type: "stat", Props: map[string]any{"label": "Sales", "value": "0"}, Extra: map[string]json.RawMessage{}}
	theme := fluidui.NeutralLight()
	widgets, _, err := BuildWidgetsWithOptions(pictureWindow(stat), "", RenderOptions{Theme: &theme, UI: fluidui.NewUI()})
	if err != nil {
		t.Fatal(err)
	}
	if findWidget(widgets, WidgetID("sales")+"::delta") != nil {
		t.Fatal("an unbound empty change has a line")
	}
	stat.Extra["bindings"] = json.RawMessage(`{"delta": {"source": "sales.change", "mode": "oneWay"}}`)
	widgets, _, err = BuildWidgetsWithOptions(pictureWindow(stat), "", RenderOptions{Theme: &theme, UI: fluidui.NewUI()})
	if err != nil {
		t.Fatal(err)
	}
	if findWidget(widgets, WidgetID("sales")+"::delta") == nil {
		t.Fatal("a bound change has nowhere to show")
	}
}
