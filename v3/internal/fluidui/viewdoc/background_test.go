package viewdoc

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestBackgroundsRoundTrip(t *testing.T) {
	for _, value := range []string{
		"#102030",
		"var(--w-accent)",
		"rgb(1 2 3 / 50%)",
		"linear-gradient(#000000, #ffffff)",
		"linear-gradient(to right, #000000, #ffffff)",
		"linear-gradient(to top left, #000000, #ffffff)",
		"linear-gradient(45deg, #ff0000 0%, #00ff00 25%, #0000ff 100%)",
		"linear-gradient(135deg, var(--w-accent), var(--w-surface) 80%)",
		"linear-gradient(.25turn, rgb(1, 2, 3), oklch(0.6 0.2 29))",
		"radial-gradient(#000000, #ffffff)",
		"radial-gradient(circle, #000000, #ffffff)",
		"radial-gradient(circle at 25% 75%, #000000, #ffffff)",
		"radial-gradient(ellipse at top left, #000000 10%, #ffffff)",
		"url(paper.png)",
		"url(assets/paper.png)",
		`url("my paper.png")`,
		"url(data:image/png;base64,AAAA)",
		"#102030 url(paper.png)",
		"#102030 linear-gradient(to right, #00000000, #000000)",
		"url(leaf.png), linear-gradient(to right, #000000, #ffffff)",
		"url(leaf.png), #102030 linear-gradient(to right, #000000, #ffffff)",
	} {
		parsed, err := ParseBackground(value)
		if err != nil {
			t.Fatalf("%q: %v", value, err)
		}
		if got := parsed.String(); got != value {
			t.Errorf("%q came back as %q", value, got)
		}
	}
}

func TestBackgroundSpacingSettles(t *testing.T) {
	for value, want := range map[string]string{
		"linear-gradient( to   right ,#000000,  #ffffff 50% )": "linear-gradient(to right, #000000, #ffffff 50%)",
		"url('paper.png')":   "url(paper.png)",
		`url("paper.png")`:   "url(paper.png)",
		"url(a.png) #102030": "#102030 url(a.png)",
		"  #102030  ":        "#102030",
	} {
		parsed, err := ParseBackground(value)
		if err != nil {
			t.Fatalf("%q: %v", value, err)
		}
		got := parsed.String()
		if got != want {
			t.Errorf("%q came out as %q, want %q", value, got, want)
		}
		again, err := ParseBackground(got)
		if err != nil || again.String() != got {
			t.Errorf("%q does not settle: %q, %v", value, again.String(), err)
		}
	}
}

func TestBackgroundKeepsWhatItRead(t *testing.T) {
	parsed, err := ParseBackground("url(leaf.png), #102030 linear-gradient(135deg, var(--w-accent), #ffffff 80%)")
	if err != nil {
		t.Fatal(err)
	}
	g := parsed.Gradient
	if parsed.Image != "leaf.png" || parsed.Color != "#102030" || g == nil || g.Radial || g.Direction != "135deg" {
		t.Fatalf("%+v", parsed)
	}
	if g.Stops[0] != (BackgroundStop{Color: "var(--w-accent)"}) || g.Stops[1] != (BackgroundStop{Color: "#ffffff", Position: "80%"}) {
		t.Fatalf("%+v", g.Stops)
	}
	g.Direction, g.Stops[1].Color = "to right", "#000000"
	if want := "url(leaf.png), #102030 linear-gradient(to right, var(--w-accent), #000000 80%)"; parsed.String() != want {
		t.Fatalf("an edit came out as %q", parsed.String())
	}
}

func TestBackgroundProblems(t *testing.T) {
	for value, want := range map[string]string{
		"nope":                                   `"nope" is not a background; use a color, linear-gradient(...)`,
		"url(a.png) center":                      `set fit and repeat with background-size`,
		"url()":                                  `names no image`,
		"linear-gradient(#000000)":               `needs two to eight colors`,
		"linear-gradient(1x, #000000, #ffffff)":  `"1x" is not a colour`,
		"linear-gradient(to middle, #000, #fff)": `is not a direction`,
		"linear-gradient(to left right, #000, #fff)": `is not a direction`,
		"linear-gradient(#000000, #ffffff 120%)":     `is not a stop position`,
		"linear-gradient(#000000, #ffffff 20px)":     `is not a stop position`,
		"linear-gradient(#000000, nope)":             `"nope" is not a colour`,
		"linear-gradient(#000000, #ffffff":           `is not closed`,
		"conic-gradient(#000000, #ffffff)":           `use linear-gradient(...) or radial-gradient(...)`,
		"radial-gradient(closest-side, #000, #fff)":  `is not a shape the renderer can draw`,
		"radial-gradient(at 5px 5px, #000, #fff)":    `is not a position`,
		"#000000, #ffffff":                           `a color goes in the last layer`,
		"url(a.png), url(b.png)":                     `has two images`,
		"linear-gradient(#000, #fff), url(a.png)":    `an image paints on top`,
		"var(--w-nothing)":                           `is not a background`,
		"#000000,":                                   `has an empty layer`,
	} {
		_, err := ParseBackground(value)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want %q", value, err, want)
		}
	}
	nine := "linear-gradient(" + strings.TrimSuffix(strings.Repeat("#000000, ", 9), ", ") + ")"
	if _, err := ParseBackground(nine); err == nil {
		t.Error("nine stops passed")
	}
}

func TestStyleValidationReadsBackgrounds(t *testing.T) {
	for key, value := range map[string]string{
		"background":          "linear-gradient(45deg, var(--w-accent), #ffffff)",
		"background-size":     "100%  100%",
		"background-repeat":   "repeat-x",
		"background-position": "top left",
	} {
		if message := styleProblem("column", key, value); message != "" {
			t.Errorf("%s: %s", key, message)
		}
	}
	for key, value := range map[string]string{
		"background":          "nope",
		"background-color":    "linear-gradient(#000, #fff)",
		"background-size":     "stretch",
		"background-repeat":   "repeat-z",
		"background-position": "somewhere",
	} {
		if message := styleProblem("column", key, value); message == "" {
			t.Errorf("%s accepted %q", key, value)
		}
	}
	for _, key := range []string{"background-size", "background-repeat", "background-position"} {
		if !containsString(StyleProperties(), key) {
			t.Errorf("%s is not a style property", key)
		}
	}
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func compileStyle(t *testing.T, style map[string]string, resolve func(string) (*fluidui.Bitmap, error)) (*fluidui.Widget, []Issue) {
	t.Helper()
	theme := fluidui.NeutralLight()
	root := &Node{ID: "root", Type: "column", Style: style}
	widgets, issues, err := BuildWidgetsWithOptions(&Window{ID: "w", Root: root, Width: 100, Height: 100}, "", RenderOptions{Theme: &theme, ResolveImage: resolve})
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range widgets {
		if w.ID == WidgetID("root") {
			return w, issues
		}
	}
	t.Fatal("no root widget")
	return nil, nil
}

func testBitmap(t *testing.T) *fluidui.Bitmap {
	t.Helper()
	bitmap, err := fluidui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4)))
	if err != nil {
		t.Fatal(err)
	}
	return bitmap
}

func TestBackgroundCompilesToPaint(t *testing.T) {
	bitmap := testBitmap(t)
	resolve := func(source string) (*fluidui.Bitmap, error) {
		if source != "paper.png" {
			return nil, fmt.Errorf("no file %s", source)
		}
		return bitmap, nil
	}
	w, issues := compileStyle(t, map[string]string{
		"background":          "#102030 url(paper.png)",
		"background-size":     "cover",
		"background-repeat":   "no-repeat",
		"background-position": "center",
	}, resolve)
	if len(issues) != 0 {
		t.Fatalf("%+v", issues)
	}
	fill := w.Surface.Fill
	if fill.Color != (color.NRGBA{0x10, 0x20, 0x30, 255}) || fill.Image == nil || fill.Image.Bitmap != bitmap {
		t.Fatalf("%+v", fill)
	}
	if m := fill.Image; m.Fit != fluidui.ImageCover || m.Repeat != fluidui.NoRepeat || m.X != .5 || m.Y != .5 {
		t.Fatalf("%+v", m)
	}
	// without the other properties, an image sits as it does in CSS
	w, _ = compileStyle(t, map[string]string{"background": "url(paper.png)"}, resolve)
	if m := w.Surface.Fill.Image; m.Fit != fluidui.ImageNone || m.Repeat != fluidui.Repeat || m.X != 0 || m.Y != 0 {
		t.Fatalf("%+v", m)
	}
	// background-color sits under an image from background
	w, _ = compileStyle(t, map[string]string{"background": "url(paper.png)", "background-color": "#ff0000"}, resolve)
	if w.Surface.Fill.Color.R != 255 || w.Surface.Fill.Image == nil {
		t.Fatalf("%+v", w.Surface.Fill)
	}
}

func TestMissingBackgroundImageIsReportedOnBackground(t *testing.T) {
	resolve := func(string) (*fluidui.Bitmap, error) { return nil, fmt.Errorf("file does not exist") }
	w, issues := compileStyle(t, map[string]string{"background": "#102030 url(gone.png)"}, resolve)
	if len(issues) != 1 || issues[0].Property != "background" || issues[0].NodeID != "root" || issues[0].Note ||
		!strings.Contains(issues[0].Message, "Image could not be loaded: gone.png") {
		t.Fatalf("%+v", issues)
	}
	if w.Surface.Fill.Image != nil || w.Surface.Fill.Color.R != 0x10 {
		t.Fatalf("the color should still paint: %+v", w.Surface.Fill)
	}
	_, issues = compileStyle(t, map[string]string{"background": "url(gone.png)"}, nil)
	if len(issues) != 1 || issues[0].Property != "background" || !strings.Contains(issues[0].Message, "requires a project asset resolver") {
		t.Fatalf("%+v", issues)
	}
}

func TestThemeTokensStayTokens(t *testing.T) {
	w, _ := compileStyle(t, map[string]string{"background": "linear-gradient(90deg, var(--w-accent), var(--w-surface) 50%, #ffffff)", "background-color": "var(--w-bg)", "border": "1px solid var(--w-border)"}, nil)
	fill := w.Surface.Fill
	if fill.Theme != fluidui.ColorBackground || w.Surface.Border.Theme != fluidui.ColorBorder {
		t.Fatalf("%+v", w.Surface)
	}
	if fill.Color != fluidui.NeutralLight().Background {
		t.Fatalf("the compiled widget holds no value for what reads it: %+v", fill)
	}
	stops := fill.Gradient.Stops
	if stops[0].Theme != fluidui.ColorPrimary || stops[1].Theme != fluidui.ColorCard || stops[1].Offset != .5 || stops[2].Theme != 0 || stops[2].Color.R != 255 {
		t.Fatalf("%+v", stops)
	}
	for token := range themeColors {
		value, ok := themeColor(token, fluidui.NeutralDark())
		if theme, known := themeToken("var(" + token + ")"); !ok || !known || theme.In(fluidui.NeutralDark()) != value {
			t.Errorf("%s reads differently as a paint", token)
		}
	}
}

func TestABackgroundLeavesAContainerOnTheWindowsTheme(t *testing.T) {
	for _, value := range []string{"var(--w-accent)", "#102030", "linear-gradient(#000000, #ffffff)"} {
		if w, _ := compileStyle(t, map[string]string{"background": value}, nil); w.Theme != nil || w.Recolor != nil {
			t.Errorf("%s gave a container a palette of its own, which stops it following the theme", value)
		}
	}
	if w, _ := compileStyle(t, map[string]string{"color": "#ff0000"}, nil); w.Theme != nil || w.Recolor.Over(fluidui.NeutralLight()).Foreground.R != 255 {
		t.Fatalf("color did not reach the palette: %+v", w.Recolor)
	}
}

// A node's own colours are read as it draws, so they follow a theme it was not compiled
// in, a token from the theme being shown and a plain colour as it is.
func TestANodesOwnColorsFollowTheTheme(t *testing.T) {
	light, dark := fluidui.NeutralLight(), fluidui.NeutralDark()
	root := &Node{ID: "root", Type: "column", Children: []*Node{
		{ID: "ink", Type: "column", Style: map[string]string{"color": "#ff0000"}},
		{ID: "go", Type: "button", Props: map[string]any{"text": "Go"}, Style: map[string]string{"background": "var(--w-danger)", "color": "var(--w-accent)"}},
		{ID: "plain", Type: "column", Style: map[string]string{"background": "var(--w-accent)"}},
	}}
	widgets, _, err := BuildWidgetsWithOptions(&Window{ID: "w", Root: root, Width: 100, Height: 100}, "", RenderOptions{Theme: &light})
	if err != nil {
		t.Fatal(err)
	}
	view := fluidui.NewUI()
	defer view.Close()
	if err := view.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	for _, theme := range []fluidui.Theme{light, dark} {
		ink, _ := view.Lookup(WidgetID("ink"))
		if palette := ink.Recolor.Over(theme); ink.Theme != nil || palette.Background != theme.Background || palette.Foreground != (color.NRGBA{R: 255, A: 255}) {
			t.Fatalf("dark %v: own color over the theme: %+v", theme.Dark, palette)
		}
		control, _ := view.Lookup(WidgetID("go"))
		// The ink is the theme's accent, not the danger colour the fill puts in its place.
		if palette := control.Recolor.Over(theme); control.Theme != nil || palette.Primary != theme.Destructive || palette.PrimaryForeground != theme.Primary {
			t.Fatalf("dark %v: a token on a control: %+v", theme.Dark, palette)
		}
		plain, _ := view.Lookup(WidgetID("plain"))
		if plain.Theme != nil || plain.Recolor != nil {
			t.Fatalf("a plain container was given a palette: %+v", plain.Recolor)
		}
	}
}

// A view's style sets the parts it names of a panel, and the skin keeps the rest.
func TestCardStyleSetsOnlyThePartsItNames(t *testing.T) {
	for name, test := range map[string]struct {
		style map[string]string
		parts fluidui.SurfaceParts
	}{
		"background":   {map[string]string{"background": "#123456"}, fluidui.SurfaceFill},
		"color":        {map[string]string{"background-color": "#123456"}, fluidui.SurfaceFill},
		"transparent":  {map[string]string{"background": "transparent"}, fluidui.SurfaceFill},
		"radius":       {map[string]string{"border-radius": "20px"}, fluidui.SurfaceRadius},
		"border":       {map[string]string{"border": "2px solid #123456"}, fluidui.SurfaceBorder},
		"border color": {map[string]string{"border-color": "#123456"}, fluidui.SurfaceBorder},
		"shadow":       {map[string]string{"box-shadow": "0 2px 8px #123456"}, fluidui.SurfaceShadow},
		"two":          {map[string]string{"background": "#123456", "border-radius": "20px"}, fluidui.SurfaceFill | fluidui.SurfaceRadius},
	} {
		t.Run(name, func(t *testing.T) {
			theme := fluidui.NeutralLight()
			root := &Node{ID: "root", Type: "column", Children: []*Node{{ID: "c", Type: "card", Style: test.style}}}
			widgets, _, err := BuildWidgetsWithOptions(&Window{ID: "w", Root: root, Width: 100, Height: 100}, "", RenderOptions{Theme: &theme})
			if err != nil {
				t.Fatal(err)
			}
			index := slices.IndexFunc(widgets, func(w *fluidui.Widget) bool { return w.ID == WidgetID("c") })
			if index < 0 {
				t.Fatal("no card")
			}
			if w := widgets[index]; w.SurfaceParts != test.parts {
				t.Fatalf("parts %b, want %b", w.SurfaceParts, test.parts)
			}
		})
	}
}

// A background that comes to nothing is no background: the card keeps its skin's fill, as
// what is under a missing image still paints.
func TestCardKeepsItsPanelWhenItsBackgroundPaintsNothing(t *testing.T) {
	for name, test := range map[string]struct {
		style map[string]string
		parts fluidui.SurfaceParts
	}{
		"not a color":   {map[string]string{"background": "muted"}, 0},
		"missing image": {map[string]string{"background": "url(gone.png)", "background-size": "cover"}, 0},
		"size alone":    {map[string]string{"background-size": "cover"}, 0},
		"with a radius": {map[string]string{"background": "muted", "border-radius": "20px"}, fluidui.SurfaceRadius},
	} {
		t.Run(name, func(t *testing.T) {
			theme := fluidui.NeutralLight()
			root := &Node{ID: "root", Type: "column", Children: []*Node{{ID: "c", Type: "card", Style: test.style}}}
			widgets, _, err := BuildWidgetsWithOptions(&Window{ID: "w", Root: root, Width: 100, Height: 100}, "", RenderOptions{Theme: &theme, ResolveImage: NewAssetResolver(t.TempDir())})
			if err != nil {
				t.Fatal(err)
			}
			index := slices.IndexFunc(widgets, func(w *fluidui.Widget) bool { return w.ID == WidgetID("c") })
			if index < 0 {
				t.Fatal("no card")
			}
			w := widgets[index]
			if w.SurfaceParts != test.parts {
				t.Fatalf("parts %b, want %b", w.SurfaceParts, test.parts)
			}
			if test.parts == 0 && w.Surface != nil {
				t.Fatalf("a whole surface would replace the panel: %+v", w.Surface)
			}
		})
	}
}

// An outlined control is no panel, and its corners give it no border.
func TestAControlsRadiusAddsNoBorder(t *testing.T) {
	theme := fluidui.NeutralLight()
	root := &Node{ID: "root", Type: "column", Children: []*Node{{ID: "t", Type: "toggle", Props: map[string]any{"variant": "outline"}, Style: map[string]string{"border-radius": "20px"}}}}
	widgets, _, err := BuildWidgetsWithOptions(&Window{ID: "w", Root: root, Width: 100, Height: 100}, "", RenderOptions{Theme: &theme})
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range widgets {
		if w.Kind != fluidui.FlexKind && w.Surface != nil && w.Surface.BorderWidth != 0 {
			t.Fatalf("%s has a border: %+v", w.ID, w.Surface)
		}
	}
}

// A border's colour alone keeps a panel's width, and its width alone keeps the colour.
func TestCardBorderPartsKeepTheOther(t *testing.T) {
	theme := fluidui.NeutralLight()
	root := &Node{ID: "root", Type: "column", Children: []*Node{
		{ID: "a", Type: "card", Style: map[string]string{"border-color": "#123456"}},
		{ID: "b", Type: "card", Style: map[string]string{"border-width": "3px"}}}}
	widgets, _, err := BuildWidgetsWithOptions(&Window{ID: "w", Root: root, Width: 100, Height: 100}, "", RenderOptions{Theme: &theme})
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]*fluidui.Widget{}
	for _, w := range widgets {
		byID[w.ID] = w
	}
	if a := byID[WidgetID("a")].Surface; a.BorderWidth != 1 {
		t.Fatalf("%+v", a)
	}
	if b := byID[WidgetID("b")].Surface; b.BorderWidth != 3 || b.Border.Theme != fluidui.ColorBorder {
		t.Fatalf("%+v", b)
	}
}

func TestOverflowClipsChildren(t *testing.T) {
	theme := fluidui.NeutralLight()
	root := &Node{ID: "root", Type: "column", Children: []*Node{
		{ID: "hidden", Type: "card", Style: map[string]string{"overflow": "hidden"}},
		{ID: "clip", Type: "column", Style: map[string]string{"overflow": "clip"}},
		{ID: "visible", Type: "card", Style: map[string]string{"overflow": "visible"}},
		{ID: "plain", Type: "card"}}}
	widgets, _, err := BuildWidgetsWithOptions(&Window{ID: "w", Root: root, Width: 100, Height: 100}, "", RenderOptions{Theme: &theme})
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range widgets {
		want, listed := map[string]bool{WidgetID("hidden"): true, WidgetID("clip"): true, WidgetID("visible"): false, WidgetID("plain"): false}[w.ID]
		if listed && w.ClipContent != want {
			t.Fatalf("%s: %v", w.ID, w.ClipContent)
		}
	}
}

func TestGradientGeometry(t *testing.T) {
	gradient := func(value string) *fluidui.Gradient {
		parsed, err := ParseBackground(value)
		if err != nil {
			t.Fatal(err)
		}
		return parsed.Gradient.paint()
	}
	if g := gradient("linear-gradient(#000, #fff)"); g.Kind != fluidui.AngledGradient || g.X0 != 180 {
		t.Fatalf("default direction: %+v", g)
	}
	if g := gradient("linear-gradient(.25turn, #000, #fff)"); g.Kind != fluidui.AngledGradient || g.X0 != 90 {
		t.Fatalf("turn: %+v", g)
	}
	for direction, want := range map[string][4]float64{
		"to right": {0, .5, 1, .5}, "to left": {1, .5, 0, .5}, "to top": {.5, 1, .5, 0}, "to bottom": {.5, 0, .5, 1},
		"to top left": {1, 1, 0, 0}, "to bottom right": {0, 0, 1, 1}, "to right bottom": {0, 0, 1, 1},
	} {
		g := gradient("linear-gradient(" + direction + ", #000, #fff)")
		if g.Kind != fluidui.LinearGradient || [4]float64{g.X0, g.Y0, g.X1, g.Y1} != want {
			t.Fatalf("%s: %+v", direction, g)
		}
	}
	if g := gradient("radial-gradient(#000, #fff)"); g.Kind != fluidui.RadialGradient || g.X0 != .5 || math.Abs(g.X1-math.Sqrt2/2) > 1e-9 {
		t.Fatalf("radial default: %+v", g)
	}
	if g := gradient("radial-gradient(circle at 25% 100%, #000, #fff)"); g.Kind != fluidui.CircleGradient || g.X0 != .25 || g.Y0 != 1 || g.X1 != 1 {
		t.Fatalf("circle: %+v", g)
	}
	if g := gradient("radial-gradient(at left, #000, #fff)"); g.Kind != fluidui.RadialGradient || g.X0 != 0 || math.Abs(g.X1-math.Sqrt2) > 1e-9 {
		t.Fatalf("off center ellipse: %+v", g)
	}
}

func TestPositions(t *testing.T) {
	for value, want := range map[string][2]float64{
		"center": {.5, .5}, "left": {0, .5}, "top": {.5, 0}, "bottom right": {1, 1}, "right bottom": {1, 1}, "top left": {0, 0},
		"25% 75%": {.25, .75}, "25%": {.25, .5}, "left 25%": {0, .25}, "center top": {.5, 0},
	} {
		x, y, ok := parsePosition(value)
		if !ok || x != want[0] || y != want[1] {
			t.Errorf("%q: %v %v %v, want %v", value, x, y, ok, want)
		}
	}
	for _, value := range []string{"", "somewhere", "1 2 3", "5px", "left right", "top bottom"} {
		if _, _, ok := parsePosition(value); ok {
			t.Errorf("%q passed", value)
		}
	}
}

// --w-muted is the muted text colour, which --w-muted-foreground also names, and the
// muted background is --w-surface-2, in light and dark.
func TestTheMutedTokens(t *testing.T) {
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for token, want := range map[string]color.NRGBA{"--w-muted": theme.MutedForeground, "--w-muted-foreground": theme.MutedForeground, "--w-surface-2": theme.Muted} {
			if got, ok := parseColor("var("+token+")", theme); !ok || got != want {
				t.Errorf("dark %v: %s is %v, want %v", theme.Dark, token, got, want)
			}
		}
	}
	for _, style := range []map[string]string{{"background": "var(--w-muted)"}, {"background-color": "var(--w-muted)"}, {"background": "linear-gradient(var(--w-bg), var(--w-muted))"}} {
		issues := validateNode(&Node{ID: "n", Type: "card", Style: style}, nil)
		if len(issues) != 1 || !issues[0].Note || !strings.Contains(issues[0].Message, "var(--w-surface-2)") {
			t.Errorf("%v: %+v", style, issues)
		}
	}
	for _, style := range []map[string]string{{"background": "var(--w-surface-2)"}, {"color": "var(--w-muted)"}, {"color": "var(--w-muted-foreground)"}, {"background": "var(--w-muted-foreground)"}} {
		if issues := validateNode(&Node{ID: "n", Type: "card", Style: style}, nil); len(issues) != 0 {
			t.Errorf("%v: %+v", style, issues)
		}
	}
	issues := validateNode(&Node{ID: "n", Type: "text", Style: map[string]string{"color": "var(--w-muted-fg)"}}, nil)
	if len(issues) != 1 || issues[0].Note || !strings.Contains(issues[0].Message, "var(--w-muted-foreground)") || !strings.Contains(issues[0].Message, "var(--w-surface-2)") {
		t.Errorf("an unknown token: %+v", issues)
	}
}

// Every token is listed once, with the theme colour it is.
func TestColorTokensAreTheThemeColors(t *testing.T) {
	listed := ColorTokens()
	if len(listed) != len(themeColors) {
		t.Fatalf("%d listed, %d known", len(listed), len(themeColors))
	}
	theme := fluidui.NeutralDark()
	for _, token := range listed {
		named, ok := themeToken(token.Token)
		if !ok {
			t.Fatalf("%s is not a token", token.Token)
		}
		if got := reflect.ValueOf(theme).FieldByNameFunc(func(name string) bool { return strings.EqualFold(name, token.Theme) }); !got.IsValid() || got.Interface() != named.In(theme) {
			t.Errorf("%s is not the theme's %s", token.Token, token.Theme)
		}
	}
}

// A running window ends at its own edge, so the page draws none; the canvas marks it.
func TestOnlyTheCanvasOutlinesThePage(t *testing.T) {
	theme := fluidui.NeutralLight()
	for _, design := range []bool{false, true} {
		root := &Node{ID: "root", Type: "page"}
		widgets, _, err := BuildWidgetsWithOptions(&Window{ID: "w", Root: root, Width: 100, Height: 100}, "", RenderOptions{Theme: &theme, Design: design})
		if err != nil {
			t.Fatal(err)
		}
		if got := widgets[0].Surface.BorderWidth; (got != 0) != design {
			t.Errorf("design=%v: border %v", design, got)
		}
	}
	root := &Node{ID: "root", Type: "page", Style: map[string]string{"border": "2px solid #123456"}}
	widgets, _, err := BuildWidgetsWithOptions(&Window{ID: "w", Root: root, Width: 100, Height: 100}, "", RenderOptions{Theme: &theme})
	if err != nil {
		t.Fatal(err)
	}
	if got := widgets[0].Surface.BorderWidth; got != 2 {
		t.Errorf("an asked-for border is %v wide", got)
	}
}
