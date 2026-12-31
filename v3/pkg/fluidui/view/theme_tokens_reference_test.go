//go:build reference && !production

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package view

import (
	"fmt"
	"image/color"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// tokenView shows the same theme token from a row, the file, a binding and an icon's
// colour, and a binding over a colour the file gives, each in large text.
type tokenLine struct{ ID, Text, Ink string }

func tokenView(t *testing.T, family, token string) (*View, *window.View, *fluidui.Property[[]tokenLine]) {
	t.Helper()
	rows := fluidui.NewProperty([]tokenLine{{"a", "WWW", token}})
	ink, over := fluidui.NewProperty(token), fluidui.NewProperty(token)
	bindings := NewBindings()
	BindRows(bindings, "shop.lines", rows)
	Bind(bindings, "shop.ink", ink)
	Bind(bindings, "shop.over", over)
	big := `"font-size": "40px", "font-weight": "bold"`
	nodes := []string{
		`{"id": "lines", "type": "list", "props": {"rowKey": "id"}, "style": {"height": "70px"}, "bindings": {"rows": {"source": "shop.lines", "mode": "oneWay"}},
		  "children": [{"id": "say", "type": "text", "props": {"text": "{row.text}"}, "style": {"color": "{row.ink}", ` + big + `}}]}`,
		`{"id": "file", "type": "text", "props": {"text": "WWW"}, "style": {"color": "` + token + `", ` + big + `}}`,
		`{"id": "bound", "type": "text", "props": {"text": "WWW"}, "style": {` + big + `}, "bindings": {"style.color": {"source": "shop.ink", "mode": "oneWay"}}}`,
		`{"id": "over", "type": "text", "props": {"text": "WWW"}, "style": {"color": "#00ff00", ` + big + `}, "bindings": {"style.color": {"source": "shop.over", "mode": "oneWay"}}}`,
		`{"id": "mark", "type": "icon", "props": {"name": "square", "size": 48, "color": "` + token + `"}}`,
	}
	source := strings.Replace(wrap(nodes...), `"family": "borealis"`, fmt.Sprintf(`"family": %q`, family), 1)
	view, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(source)}}, "a.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	var failures []error
	view.onError = func(err error) { failures = append(failures, err) }
	t.Cleanup(func() {
		if len(failures) > 0 {
			t.Errorf("the view reported %v", failures)
		}
	})
	native := mountedView(t, view)
	layOut(t, native)
	native.Update()
	layOut(t, native)
	return view, native, rows
}

// drawnInk draws the view in its theme and reports, for each widget, the drawn colour
// nearest to want and how far from it that is.
func drawnInk(t *testing.T, native *window.View, ids map[string]string, want color.NRGBA) map[string]int {
	t.Helper()
	bounds := layOut(t, native)
	renderer, err := fluidui.NewRenderer(int(bounds.W), int(bounds.H), 1, native.Theme)
	if err != nil {
		t.Fatal(err)
	}
	defer renderer.Close()
	native.UI.Draw(renderer)
	picture := renderer.Image()
	distance := map[string]int{}
	for name, id := range ids {
		box, ok := native.UI.Bounds(id)
		if !ok || box.W < 1 || box.H < 1 {
			t.Fatalf("%s has no bounds", name)
		}
		best := 1 << 30
		for y := int(box.Y); y < int(box.Y+box.H); y++ {
			for x := int(box.X); x < int(box.X+box.W); x++ {
				got := picture.RGBAAt(x, y)
				d := max(abs(int(got.R)-int(want.R)), abs(int(got.G)-int(want.G)), abs(int(got.B)-int(want.B)))
				best = min(best, d)
			}
		}
		distance[name] = best
	}
	return distance
}

func abs(n int) int { return max(n, -n) }

// A theme token from a row, a binding, the file and an icon's colour shows the theme
// being shown, in light and after a switch to dark and back, in each skin, without
// the row or the binding changing. A binding over the file's colour stays the
// binding's through the switch.
func TestThemeTokensFollowAnAppearanceChange(t *testing.T) {
	tokens := map[string]func(fluidui.Theme) color.NRGBA{
		"var(--w-danger)":           func(theme fluidui.Theme) color.NRGBA { return theme.Destructive },
		"var(--w-muted)":            func(theme fluidui.Theme) color.NRGBA { return theme.MutedForeground },
		"var(--w-muted-foreground)": func(theme fluidui.Theme) color.NRGBA { return theme.MutedForeground },
	}
	for _, family := range []string{"borealis", "australis"} {
		for token, want := range tokens {
			t.Run(family+" "+token, func(t *testing.T) { tokenFollowsTheTheme(t, family, token, want) })
		}
	}
}

func tokenFollowsTheTheme(t *testing.T, family, token string, want func(fluidui.Theme) color.NRGBA) {
	view, native, _ := tokenView(t, family, token)
	ids := map[string]string{
		"row":     rowWidget(native.UI, "lines", 0, "say").ID,
		"file":    viewdoc.WidgetID("file"),
		"binding": viewdoc.WidgetID("bound"),
		"over":    viewdoc.WidgetID("over"),
		"icon":    viewdoc.WidgetID("mark"),
	}
	for _, appearance := range []Appearance{AppearanceLight, AppearanceDark, AppearanceLight} {
		view.SetAppearance(appearance)
		native.Update()
		native.OnThemeFrame(native.Theme) // as the window does for each theme it shows
		if native.Theme.Dark != (appearance == AppearanceDark) {
			t.Fatalf("the theme did not change to %v", appearance)
		}
		for name, d := range drawnInk(t, native, ids, want(native.Theme)) {
			if d > 24 {
				t.Errorf("dark %v: %s drew nothing near %s, %v (nearest is %d away)", native.Theme.Dark, name, token, want(native.Theme), d)
			}
		}
	}
}

// A row built after a switch takes the theme being shown, and so does one that
// changes after it.
func TestARowBuiltAfterASwitchFollowsTheTheme(t *testing.T) {
	view, native, rows := tokenView(t, "borealis", "var(--w-muted)")
	view.SetAppearance(AppearanceDark)
	native.Update()
	native.OnThemeFrame(native.Theme)
	rows.Set([]tokenLine{{"a", "MMM", "var(--w-muted)"}})
	native.Update()
	layOut(t, native)
	native.Update()
	ids := map[string]string{"row": rowWidget(native.UI, "lines", 0, "say").ID}
	if d := drawnInk(t, native, ids, native.Theme.MutedForeground)["row"]; d > 24 {
		t.Fatalf("the row drew nothing near the dark muted colour (nearest is %d away)", d)
	}
}
