//go:build !production

package view

import (
	"errors"
	"image/color"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type order struct {
	ID, Status, Tone, Ink, Width, Faded string
}

const toneList = `{"id": "orders", "type": "list", "props": {"rowKey": "id"},
  "bindings": {"rows": {"source": "shop.orders", "mode": "oneWay"}},
  "children": [{"id": "row", "type": "row", "children": [
    {"id": "state", "type": "badge", "props": {"text": "{row.status}", "variant": "{row.tone}"},
      "style": {"background": "{row.ink}", "width": "{row.width}", "opacity": "{row.faded}"}}]}]}`

func toneView(t *testing.T, rows *fluidui.Property[[]order]) (*View, *[]error) {
	t.Helper()
	bindings := NewBindings()
	BindRows(bindings, "shop.orders", rows)
	view, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(toneList))}}, "a.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	failures := &[]error{}
	view.onError = func(err error) { *failures = append(*failures, err) }
	return view, failures
}

// A row chooses its badge's variant and its style from its fields, checked as the
// file's own values are, and a row whose data changes shows it in place.
func TestARowChoosesItsVariantAndStyle(t *testing.T) {
	rows := fluidui.NewProperty([]order{
		{ID: "a", Status: "New", Tone: "accent", Ink: "#ff0000", Width: "80px", Faded: "0.5"},
		{ID: "b", Status: "Shipped", Tone: "neutral"},
	})
	view, failures := toneView(t, rows)
	native := mountedView(t, view)
	layOut(t, native)
	native.Update()
	layOut(t, native)
	badge := func(i int) *fluidui.Widget { return rowWidget(native.UI, "orders", i, "state") }
	if badge(0) == nil || badge(1) == nil {
		t.Fatal("the rows are not there")
	}
	if badge(0).Variant != fluidui.Default || badge(1).Variant != fluidui.Secondary {
		t.Fatalf("variants %q and %q", badge(0).Variant, badge(1).Variant)
	}
	if badge(0).Surface == nil || badge(0).Surface.Fill.Color != (color.NRGBA{R: 255, A: 255}) {
		t.Fatalf("the first row's background: %+v", badge(0).Surface)
	}
	if badge(1).Surface != nil && badge(1).Surface.Fill.Color.A != 0 {
		t.Fatalf("a row with no colour has one: %+v", badge(1).Surface)
	}
	if badge(0).Flex.Width != fluidui.Px(80) || badge(0).Opacity == nil || *badge(0).Opacity != .5 {
		t.Fatalf("width %v, opacity %v", badge(0).Flex.Width, badge(0).Opacity)
	}
	if len(*failures) > 0 {
		t.Fatal(*failures)
	}

	shown := badge(1)
	next := append([]order(nil), rows.Get()...)
	next[1].Tone, next[1].Ink = "success", "rgb(0, 128, 0)"
	rows.Set(next)
	native.Update()
	layOut(t, native)
	if badge(1) != shown {
		t.Fatal("the row was built again rather than changed")
	}
	if badge(1).Variant != fluidui.Default || badge(1).Tone != fluidui.ToneSuccess {
		t.Fatalf("after the change: %q %q", badge(1).Variant, badge(1).Tone)
	}
	if badge(1).Surface == nil || badge(1).Surface.Fill.Color != (color.NRGBA{G: 128, A: 255}) {
		t.Fatalf("after the change, the background: %+v", badge(1).Surface)
	}
}

// A value the badge cannot take shows its default, and is said once however often
// the row shows it.
func TestARowsUnknownChoiceShowsTheDefaultAndIsSaidOnce(t *testing.T) {
	rows := fluidui.NewProperty([]order{
		{ID: "a", Status: "New", Tone: "loud", Ink: "not a colour"},
		{ID: "b", Status: "Old", Tone: "loud"},
	})
	view, failures := toneView(t, rows)
	native := mountedView(t, view)
	layOut(t, native)
	native.Update()
	badge := func(i int) *fluidui.Widget { return rowWidget(native.UI, "orders", i, "state") }
	// A badge's default is neutral, its quiet look.
	if badge(0).Variant != fluidui.Secondary || badge(0).Tone != fluidui.ToneNone {
		t.Fatalf("an unknown variant shows %q %q", badge(0).Variant, badge(0).Tone)
	}
	if badge(0).Surface != nil && badge(0).Surface.Fill.Color.A != 0 {
		t.Fatalf("a colour that is not one paints: %+v", badge(0).Surface)
	}
	for range 5 {
		next := append([]order(nil), rows.Get()...)
		next[0].Status += "!"
		rows.Set(next)
		native.Update()
	}
	var variant, ink int
	for _, err := range *failures {
		switch text := err.Error(); {
		case strings.Contains(text, `"loud"`) && strings.Contains(text, "variant"):
			variant++
		case strings.Contains(text, "background:"):
			ink++
		default:
			t.Errorf("unexpected: %v", err)
		}
	}
	if variant != 1 || ink != 1 {
		t.Fatalf("said the variant %d times and the colour %d times: %v", variant, ink, *failures)
	}
}

// A binding sets a variant and a style value as a row does, and an unknown one shows
// the default and is said once.
func TestAppearanceBinding(t *testing.T) {
	tone, ink, wide := fluidui.NewProperty(""), fluidui.NewProperty(""), fluidui.NewProperty("")
	bindings := NewBindings()
	Bind(bindings, "shop.tone", tone)
	Bind(bindings, "shop.ink", ink)
	Bind(bindings, "shop.wide", wide)
	badge := `{"id": "state", "type": "badge", "props": {"text": "Open", "variant": "outline"}, "style": {"background": "#0000ff"},
	  "bindings": {"variant": {"source": "shop.tone", "mode": "oneWay"}, "style.background": {"source": "shop.ink", "mode": "oneWay"},
	    "style.width": {"source": "shop.wide", "mode": "oneWay"}}}`
	view, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(badge))}}, "a.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	var failures []error
	view.onError = func(err error) { failures = append(failures, err) }
	native := mountedView(t, view)
	native.Update()
	w, _ := native.UI.Lookup(viewdoc.WidgetID("state"))
	// Empty, it shows what the file says.
	if w.Variant != fluidui.Outline || w.Surface == nil || w.Surface.Fill.Color != (color.NRGBA{B: 255, A: 255}) {
		t.Fatalf("before Go has a value: %q %+v", w.Variant, w.Surface)
	}
	tone.Set("destructive")
	ink.Set("#00ff00")
	wide.Set("120px")
	native.Update()
	if w.Variant != fluidui.Destructive || w.Surface.Fill.Color != (color.NRGBA{G: 255, A: 255}) || w.Flex.Width != fluidui.Px(120) {
		t.Fatalf("after Go set them: %q %+v %v", w.Variant, w.Surface.Fill, w.Flex.Width)
	}
	if w.Text != "Open" {
		t.Fatalf("the text went: %q", w.Text)
	}
	tone.Set("warning")
	native.Update()
	if w.Variant != fluidui.Default || w.Tone != fluidui.ToneWarning {
		t.Fatalf("a badge's own word: %q %q", w.Variant, w.Tone)
	}
	for range 3 {
		tone.Set("loud")
		native.Update()
		tone.Set("secondary")
		native.Update()
	}
	tone.Set("loud")
	native.Update()
	if w.Variant != fluidui.Secondary || w.Tone != fluidui.ToneNone {
		t.Fatalf("an unknown variant shows %q %q", w.Variant, w.Tone)
	}
	if len(failures) != 1 || !strings.Contains(failures[0].Error(), `"loud"`) {
		t.Fatalf("failures: %v", failures)
	}
}

// A binding of how a node looks is checked as any other: the node must have it, and
// it is one-way.
func TestAppearanceBindingIsChecked(t *testing.T) {
	bindings := NewBindings()
	Bind(bindings, "shop.tone", fluidui.NewProperty(""))
	for name, node := range map[string]string{
		"a text has no variant": `{"id": "t", "type": "text", "props": {"text": "x"}, "bindings": {"variant": {"source": "shop.tone", "mode": "oneWay"}}}`,
		"one-way only":          `{"id": "b", "type": "badge", "props": {"text": "x"}, "bindings": {"variant": {"source": "shop.tone", "mode": "twoWay"}}}`,
		"no such style":         `{"id": "b", "type": "badge", "props": {"text": "x"}, "bindings": {"style.margin": {"source": "shop.tone", "mode": "oneWay"}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(node))}}, "a.view.json", bindings); err == nil {
				t.Fatal("loaded")
			}
		})
	}
}

// A row template's {row.x} in a choice or a style is no mistake in the file, and a
// tool's stand-in rows, which hold the fields' names, say nothing about it.
func TestARowsChoiceIsNotRejectedAndStandInsAreQuiet(t *testing.T) {
	manifest := `{"version": 1, "properties": [{"name": "shop.orders", "type": "[]Order", "fields": [
	  {"name": "id", "type": "string", "go": "ID"}, {"name": "status", "type": "string"}, {"name": "tone", "type": "string"},
	  {"name": "ink", "type": "string"}, {"name": "width", "type": "string"}, {"name": "faded", "type": "string"}]}]}`
	bindings, err := ManifestBindings([]byte(manifest))
	if err != nil {
		t.Fatal(err)
	}
	view, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(toneList))}}, "a.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	if warnings := view.Warnings(); len(warnings) > 0 {
		t.Fatalf("warnings: %v", warnings)
	}
	var failures []error
	view.onError = func(err error) { failures = append(failures, err) }
	native := mountedView(t, view)
	layOut(t, native)
	native.Update()
	if len(failures) > 0 {
		t.Fatalf("stand-in rows said: %v", failures)
	}
}

// wails3 edit check says when the sample rows lack a field the template names, or
// give a value it cannot take.
func TestSampleRowsAreChecked(t *testing.T) {
	list := strings.Replace(toneList, `"props": {"rowKey": "id"}`,
		`"props": {"rowKey": "id", "sampleRows": [{"id": "1", "status": "New", "tone": "accent", "ink": "#ff0000", "width": "80px"}, {"id": "2", "status": "Old", "tone": "loud", "ink": "#00ff00", "width": "8 miles"}]}`, 1)
	rows := fluidui.NewProperty([]order{})
	bindings := NewBindings()
	BindRows(bindings, "shop.orders", rows)
	view, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(list))}}, "a.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	var said []string
	for _, warning := range view.Warnings() {
		if !warning.Warning {
			t.Errorf("not a warning: %v", warning)
		}
		said = append(said, warning.String())
	}
	all := strings.Join(said, "\n")
	for _, want := range []string{`no sample row has "faded"`, `sample row 2, invalid value "loud"`, `sample row 2, "8 miles" is not a length`} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q in:\n%s", want, all)
		}
	}
	if len(said) != 3 {
		t.Fatalf("said:\n%s", all)
	}
}

// A bound variant shows as the same variant written in the file does, for each
// component a binding can set the variant of and each of its variants.
func TestEveryBoundVariantShowsAsTheFilesWould(t *testing.T) {
	type look struct {
		variant fluidui.Variant
		tone    fluidui.Tone
	}
	looks := func(native *window.View) map[string]look {
		out := map[string]look{}
		for _, info := range native.UI.Inspect() {
			if strings.HasPrefix(info.ID, viewdoc.WidgetID("n")) {
				w, _ := native.UI.Lookup(info.ID)
				out[info.ID] = look{w.Variant, w.Tone}
			}
		}
		return out
	}
	for _, nodeType := range []string{"badge", "button", "iconbutton", "alert", "toggle", "toggle-group", "dropdown"} {
		spec, _ := viewdoc.Component(nodeType)
		var field viewdoc.PropertySpec
		for _, candidate := range spec.Props {
			if candidate.Key == "variant" {
				field = candidate
			}
		}
		if !viewdoc.IsAppearanceTarget("variant", nodeType) || len(field.Options) == 0 {
			t.Fatalf("%s: not offered", nodeType)
		}
		for _, option := range viewdoc.RuntimeOptions(nodeType, field) {
			t.Run(nodeType+"/"+option, func(t *testing.T) {
				static := `{"id": "n", "type": "` + nodeType + `", "props": {"variant": "` + option + `"}}`
				staticView, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(static))}}, "a.view.json", NewBindings())
				if err != nil {
					t.Fatal(err)
				}
				want := looks(mountedView(t, staticView))
				tone := fluidui.NewProperty("")
				bindings := NewBindings()
				Bind(bindings, "shop.tone", tone)
				bound := `{"id": "n", "type": "` + nodeType + `", "bindings": {"variant": {"source": "shop.tone", "mode": "oneWay"}}}`
				view, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(bound))}}, "a.view.json", bindings)
				if err != nil {
					t.Fatal(err)
				}
				var failures []error
				view.onError = func(err error) { failures = append(failures, err) }
				native := mountedView(t, view)
				native.Update()
				tone.Set(option)
				native.Update()
				if got := looks(native); !reflect.DeepEqual(got, want) {
					t.Fatalf("bound %v, in the file %v", got, want)
				}
				if len(failures) > 0 {
					t.Fatal(failures)
				}
			})
		}
	}
	for _, nodeType := range []string{"tabs", "popover", "theme-toggle", "text"} {
		if viewdoc.IsAppearanceTarget("variant", nodeType) {
			t.Errorf("a %s's variant is offered to a binding that would not show it", nodeType)
		}
	}
}

// A page still binds what it always could, beside how its nodes look.
func TestAPageStillBindsVisibleAndState(t *testing.T) {
	bindings := NewBindings()
	Bind(bindings, "shop.shown", fluidui.NewProperty(true))
	Bind(bindings, "shop.state", fluidui.NewProperty(""))
	page := `{"version": 1, "windows": [{"id": "main", "title": "A", "width": 400, "height": 300, "root":
	  {"id": "root", "type": "page", "bindings": {"visible": {"source": "shop.shown", "mode": "oneWay"}, "state": {"source": "shop.state", "mode": "oneWay"}},
	   "children": [{"id": "t", "type": "text", "props": {"text": "x"}}]}}]}`
	before, errBefore := bindingTarget("visible", "page")
	if !errBefore || before.kind != viewdoc.KindBool {
		t.Fatal("a page's visible is not a binding target")
	}
	if _, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(page)}}, "a.view.json", bindings); err != nil {
		var failed *ViewError
		if errors.As(err, &failed) {
			for _, d := range failed.Diagnostics {
				if strings.Contains(d.Message, "cannot bind") {
					t.Fatal(d)
				}
			}
		}
	}
}

// A text's colour comes from its row, and from a binding, through how it paints.
func TestATextsColourFromARowAndABinding(t *testing.T) {
	type line struct{ ID, Text, Ink string }
	rows := fluidui.NewProperty([]line{{"a", "Red", "#ff0000"}})
	ink := fluidui.NewProperty("")
	bindings := NewBindings()
	BindRows(bindings, "shop.lines", rows)
	Bind(bindings, "shop.ink", ink)
	list := `{"id": "lines", "type": "list", "props": {"rowKey": "id"}, "bindings": {"rows": {"source": "shop.lines", "mode": "oneWay"}},
	  "children": [{"id": "say", "type": "text", "props": {"text": "{row.text}"}, "style": {"color": "{row.ink}"}}]}`
	bound := `{"id": "free", "type": "text", "props": {"text": "Free"}, "bindings": {"style.color": {"source": "shop.ink", "mode": "oneWay"}}}`
	view, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(list, bound))}}, "a.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	layOut(t, native)
	native.Update()
	say := rowWidget(native.UI, "lines", 0, "say")
	free, _ := native.UI.Lookup(viewdoc.WidgetID("free"))
	inkOf := func(w *fluidui.Widget) color.NRGBA { return w.Recolor.Over(native.Theme).Foreground }
	if say == nil || inkOf(say) != (color.NRGBA{R: 255, A: 255}) {
		t.Fatalf("the row's text: %+v", say)
	}
	if inkOf(free) == (color.NRGBA{G: 255, A: 255}) {
		t.Fatal("green before Go said so")
	}
	ink.Set("#00ff00")
	native.Update()
	if inkOf(free) != (color.NRGBA{G: 255, A: 255}) || free.Paint == nil {
		t.Fatalf("after Go set it: %+v", free.Recolor)
	}
	next := []line{{"a", "Blue", "#0000ff"}}
	rows.Set(next)
	native.Update()
	if say := rowWidget(native.UI, "lines", 0, "say"); inkOf(say) != (color.NRGBA{B: 255, A: 255}) {
		t.Fatalf("after the row changed: %+v", say.Recolor)
	}
}
