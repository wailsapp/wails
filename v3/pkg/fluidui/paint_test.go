package fluidui

import (
	"encoding/json"
	"image"
	"image/color"
	"strings"
	"testing"
)

func paintBitmap(t *testing.T) *Bitmap {
	t.Helper()
	bitmap, err := NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4)))
	if err != nil {
		t.Fatal(err)
	}
	return bitmap
}

func TestBackgroundComposesWithRadiusInEitherOrder(t *testing.T) {
	blue := Solid(color.NRGBA{B: 255, A: 255})
	first := idFlexColumn("a").Radius(12).Background(blue)
	second := idFlexColumn("b").Background(blue).Radius(12)
	for _, e := range []Element{first, second} {
		s := e.Widget.Surface
		if s == nil || s.Radius != 12 || s.Fill.Color.B != 255 {
			t.Fatalf("%s: %+v", e.Widget.ID, s)
		}
	}
}

func TestSurfaceModifiersKeepEachOther(t *testing.T) {
	blue, red := Solid(color.NRGBA{B: 255, A: 255}), Solid(color.NRGBA{R: 255, A: 255})
	e := idFlexColumn("a").Background(blue).Border(2, red).Shadow(Elevation(2)...).Radius(6).Background(red)
	s := e.Widget.Surface
	if s.Radius != 6 || s.BorderWidth != 2 || s.Border.Color.R != 255 || len(s.Shadows) == 0 || s.Fill.Color.R != 255 {
		t.Fatalf("%+v", s)
	}
}

func TestBackgroundDoesNotShareAStyle(t *testing.T) {
	style := &SurfaceStyle{Radius: 3}
	a := idFlexColumn("a")
	a.Widget.Surface = style
	a.Background(Solid(color.NRGBA{A: 255}))
	if style.Fill.Color.A != 0 {
		t.Fatal("Background changed a style the caller holds")
	}
}

func TestBackgroundReachesACompoundElement(t *testing.T) {
	fill := Solid(color.NRGBA{G: 255, A: 255})
	e := idDialog("d").Background(fill).built()
	if e.Widget.Surface == nil || e.Widget.Surface.Fill.Color.G != 255 {
		t.Fatalf("surface did not carry over: %+v", e.Widget.Surface)
	}
}

func TestPaintConstructors(t *testing.T) {
	bitmap := paintBitmap(t)
	if p := Solid(ColorPrimary); p.Theme != ColorPrimary || p.Color != (color.NRGBA{}) {
		t.Fatalf("%+v", p)
	}
	if p := Solid(color.White); p.Color != (color.NRGBA{255, 255, 255, 255}) {
		t.Fatalf("%+v", p)
	}
	if p := BitmapFill(bitmap); p.Image.Fit != ImageCover || p.Image.Repeat != NoRepeat || p.Image.X != .5 {
		t.Fatalf("%+v", p.Image)
	}
	if p := TileFill(bitmap); p.Image.Fit != ImageNone || p.Image.Repeat != Repeat || p.Image.X != 0 {
		t.Fatalf("%+v", p.Image)
	}
	base := BitmapFill(bitmap)
	changed := base.Fit(ImageContain).Repeat(RepeatX).Position(0, 1)
	if base.Image.Fit != ImageCover || changed.Image.Fit != ImageContain || changed.Image.Repeat != RepeatX || changed.Image.Y != 1 {
		t.Fatalf("base %+v changed %+v", base.Image, changed.Image)
	}
	if p := Solid(color.White).Fit(ImageContain); p.Image != nil {
		t.Fatal("Fit made an image")
	}
	under := LinearFill(90, color.Black, color.White)
	layered := base.Over(under.Over(Solid(ColorCard)))
	if layered.Image == nil || layered.Gradient == nil || layered.Theme != ColorCard {
		t.Fatalf("%+v", layered)
	}
}

func TestGradientStopsAreSpacedAsCSSSpacesThem(t *testing.T) {
	c := color.NRGBA{A: 255}
	for _, tc := range []struct {
		colors []color.Color
		want   []float64
	}{
		{[]color.Color{c, c}, []float64{0, 1}},
		{[]color.Color{c, c, c}, []float64{0, .5, 1}},
		{[]color.Color{c, Stop(.2, c), c}, []float64{0, .2, 1}},
		{[]color.Color{Stop(.2, c), c, Stop(.8, c)}, []float64{.2, .5, .8}},
		{[]color.Color{c, Stop(.6, c), Stop(.4, c), c}, []float64{0, .6, .6, 1}},
		{[]color.Color{Stop(.6, c), c, Stop(.2, c)}, []float64{.6, .6, .6}},
	} {
		stops := gradientStops(tc.colors)
		for i, want := range tc.want {
			if got := stops[i].Offset; got < want-1e-9 || got > want+1e-9 {
				t.Fatalf("%v: stop %d at %v, want %v", tc.want, i, got, want)
			}
		}
	}
}

func TestStopKeepsATheme(t *testing.T) {
	if s := Stop(.5, ColorAccent); s.Theme != ColorAccent || s.Color != (color.NRGBA{}) {
		t.Fatalf("%+v", s)
	}
	stops := gradientStops([]color.Color{ColorPrimary, Stop(.3, ColorAccent)})
	if stops[0].Theme != ColorPrimary || stops[1].Theme != ColorAccent || stops[1].Offset != .3 {
		t.Fatalf("%+v", stops)
	}
}

func TestEveryThemeColorResolves(t *testing.T) {
	theme := NeutralDark()
	for c := ColorBackground; c <= ColorSidebar; c++ {
		if c.In(theme).A == 0 {
			t.Fatalf("theme colour %d is empty", c)
		}
		if r, g, b, a := c.RGBA(); r|g|b|a == 0 {
			t.Fatalf("theme colour %d reads as nothing", c)
		}
	}
	if (ThemeColor(0)).In(theme) != (color.NRGBA{}) {
		t.Fatal("no theme colour resolved to something")
	}
}

func TestResolveSurfaceLeavesTheOriginal(t *testing.T) {
	gradient := LinearFill(90, ColorPrimary, color.White)
	style := SurfaceStyle{Fill: gradient, Border: Solid(ColorBorder)}
	theme := NeutralDark()
	resolved := resolveSurface(style, theme)
	if resolved.Fill.Gradient.Stops[0].Color != theme.Primary || resolved.Fill.Gradient.Stops[0].Theme != 0 || resolved.Border.Color != theme.Border {
		t.Fatalf("%+v", resolved)
	}
	if gradient.Gradient.Stops[0].Theme != ColorPrimary {
		t.Fatal("resolving changed the widget's own gradient")
	}
	plain := SurfaceStyle{Fill: LinearFill(90, color.Black, color.White)}
	if resolveSurface(plain, theme).Fill.Gradient != plain.Fill.Gradient {
		t.Fatal("a style with no theme colours was copied")
	}
}

func TestValidateSurfaceImagePaint(t *testing.T) {
	bitmap := paintBitmap(t)
	for name, style := range map[string]SurfaceStyle{
		"a surface border cannot be an image": {Border: BitmapFill(bitmap)},
		"unknown image fit":                   {Fill: BitmapFill(bitmap).Fit("stretch")},
		"unknown image repeat":                {Fill: BitmapFill(bitmap).Repeat(9)},
		"image fade":                          {Fill: Paint{Image: &ImagePaint{Bitmap: bitmap, Fade: 2}}},
		"image position":                      {Fill: BitmapFill(bitmap).Position(2e4, 0)},
		"unknown theme colour":                {Fill: Paint{Theme: 200}},
	} {
		err := validateSurface(&style)
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Fatalf("want %q, got %v", name, err)
		}
	}
	if err := validateSurface(&SurfaceStyle{Fill: BitmapFill(nil)}); err != nil {
		t.Fatalf("a nil bitmap paints nothing: %v", err)
	}
	gradient := func(kind GradientKind, x1 float64) *SurfaceStyle {
		return &SurfaceStyle{Fill: Paint{Gradient: &Gradient{Kind: kind, X1: x1, Stops: []ColorStop{{}, {Offset: 1}}}}}
	}
	if err := validateSurface(gradient(AngledGradient, 0)); err != nil {
		t.Fatal(err)
	}
	if err := validateSurface(gradient(CircleGradient, 0)); err == nil {
		t.Fatal("a circle with no radius passed")
	}
	if err := validateSurface(gradient(CircleGradient+1, 1)); err == nil {
		t.Fatal("an unknown kind passed")
	}
}

func TestImagePaintTile(t *testing.T) {
	bitmap := paintBitmap(t) // 4x4
	box := Rect{X: 10, Y: 20, W: 40, H: 20}
	for name, tc := range map[string]struct {
		paint ImagePaint
		want  Rect
	}{
		"cover":   {ImagePaint{Bitmap: bitmap, X: .5, Y: .5}, Rect{10, 10, 40, 40}},
		"contain": {ImagePaint{Bitmap: bitmap, Fit: ImageContain}, Rect{10, 20, 20, 20}},
		"fill":    {ImagePaint{Bitmap: bitmap, Fit: ImageFill}, box},
		"none":    {ImagePaint{Bitmap: bitmap, Fit: ImageNone, X: 1, Y: 1}, Rect{46, 36, 4, 4}},
	} {
		if got := tc.paint.Tile(box); got != tc.want {
			t.Fatalf("%s: %+v, want %+v", name, got, tc.want)
		}
	}
	if got := (ImagePaint{}).Tile(box); got != (Rect{}) {
		t.Fatalf("no image: %+v", got)
	}
}

func TestBlendImage(t *testing.T) {
	a, b := &ImagePaint{Bitmap: paintBitmap(t)}, &ImagePaint{Bitmap: paintBitmap(t), Fit: ImageContain}
	if blendImage(nil, nil, .5) != nil || blendImage(&ImagePaint{}, nil, .5) != nil {
		t.Fatal("no image from nothing")
	}
	if got := blendImage(nil, b, .25); got.Bitmap != b.Bitmap || got.Fade != .75 {
		t.Fatalf("fading in: %+v", got)
	}
	if got := blendImage(a, nil, .25); got.Bitmap != a.Bitmap || got.Fade != .25 {
		t.Fatalf("fading out: %+v", got)
	}
	if got := blendImage(a, b, .25); got.Bitmap != a.Bitmap || got.Fade != .5 {
		t.Fatalf("first half of a change: %+v", got)
	}
	if got := blendImage(a, b, .5); got.Bitmap != b.Bitmap || got.Fade != 1 {
		t.Fatalf("half way shows neither: %+v", got)
	}
	if got := blendImage(a, b, .75); got.Bitmap != b.Bitmap || got.Fade != .5 {
		t.Fatalf("second half of a change: %+v", got)
	}
	same := &ImagePaint{Bitmap: a.Bitmap, Fit: ImageContain}
	if got := blendImage(a, same, .3); got.Bitmap != a.Bitmap || got.Fade != 0 || got.Fit != ImageContain {
		t.Fatalf("the same bitmap stays up: %+v", got)
	}
}

func TestBlendPaintBetweenGradientKinds(t *testing.T) {
	a, b := LinearFill(180, color.Black, color.White), RadialFill(color.Black, color.White)
	got := blendPaint(a, b, .5).Gradient
	if got.Kind != RadialGradient || got.X1 != b.Gradient.X1 || got.X0 != .5 {
		t.Fatalf("an angle leaked into a radial gradient: %+v", got)
	}
	if err := validateGradient(got); err != nil {
		t.Fatal(err)
	}
}

func TestMorphChangesAnImageWithoutFailing(t *testing.T) {
	view := NewUI()
	defer view.Close()
	panel := idFlexColumn("panel").Size(100, 100).Background(BitmapFill(paintBitmap(t)))
	if err := view.AddTree(panel); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 200, H: 200}); err != nil {
		t.Fatal(err)
	}
	target, err := view.CaptureComponentMorph("panel")
	if err != nil {
		t.Fatal(err)
	}
	next := paintBitmap(t)
	target.Parts[0].Surface.Fill = BitmapFill(next)
	if err := view.MorphComponent("panel", target, Transition{Duration: 1}); err != nil {
		t.Fatal(err)
	}
	w, _ := view.Lookup("panel")
	view.AnimationTime = .02 // (the default easing is past half way well before .25)
	view.stepComponentMorph(w)
	shown := view.componentSurface(w)
	if shown.Fill.Image == nil || shown.Fill.Image.Bitmap == next {
		t.Fatalf("first half of the morph: %+v", shown.Fill.Image)
	}
	view.AnimationTime = .75
	view.stepComponentMorph(w)
	if shown = view.componentSurface(w); shown.Fill.Image == nil || shown.Fill.Image.Bitmap != next {
		t.Fatalf("second half of the morph: %+v", shown.Fill.Image)
	}
}

func TestMorphResolvesThemeColors(t *testing.T) {
	view := NewUI()
	defer view.Close()
	view.renderTheme = NeutralDark()
	if err := view.AddTree(idFlexColumn("panel").Size(100, 100).Background(Solid(ColorPrimary))); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 200, H: 200}); err != nil {
		t.Fatal(err)
	}
	target, err := view.CaptureComponentMorph("panel")
	if err != nil {
		t.Fatal(err)
	}
	target.Parts[0].Surface.Fill = Solid(ColorDestructive)
	if err := view.MorphComponent("panel", target, Transition{Duration: 1}); err != nil {
		t.Fatal(err)
	}
	w, _ := view.Lookup("panel")
	view.AnimationTime = .5
	view.stepComponentMorph(w)
	shown := view.componentSurface(w).Fill
	if shown.Theme != 0 || shown.Color == (color.NRGBA{}) || shown.Color == NeutralDark().Primary {
		t.Fatalf("mid morph: %+v", shown)
	}
}

func TestImagePaintSurvivesASavedSnapshot(t *testing.T) {
	snapshot := ComponentMorph{Root: "panel", Parts: []ComponentMorphPart{{ID: "panel", Surface: &SurfaceStyle{Fill: BitmapFill(paintBitmap(t))}}}}
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	var loaded ComponentMorph
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatal(err)
	}
	image := loaded.Parts[0].Surface.Fill.Image
	if image == nil || image.Bitmap != nil || image.Fit != ImageCover {
		t.Fatalf("%+v", image)
	}
	if err := validateSurface(loaded.Parts[0].Surface); err != nil {
		t.Fatal(err)
	}
}

func TestCloneSurfaceCopiesTheImagePaint(t *testing.T) {
	style := &SurfaceStyle{Fill: BitmapFill(paintBitmap(t))}
	clone := cloneSurface(style)
	clone.Fill.Image.Fit = ImageContain
	if style.Fill.Image.Fit != ImageCover || clone.Fill.Image.Bitmap != style.Fill.Image.Bitmap {
		t.Fatalf("%+v %+v", style.Fill.Image, clone.Fill.Image)
	}
}

func TestReuseKeySeesEveryPartOfAnImage(t *testing.T) {
	bitmap := paintBitmap(t)
	base := rpaint(1, BitmapFill(bitmap))
	if rpaint(1, BitmapFill(bitmap)) != base {
		t.Fatal("the same paint has a different key")
	}
	for name, p := range map[string]Paint{
		"bitmap":   BitmapFill(paintBitmap(t)),
		"fit":      BitmapFill(bitmap).Fit(ImageContain),
		"repeat":   BitmapFill(bitmap).Repeat(Repeat),
		"position": BitmapFill(bitmap).Position(0, 0),
		"color":    BitmapFill(bitmap).Over(Solid(color.White)),
		"theme":    BitmapFill(bitmap).Over(Solid(ColorCard)),
	} {
		if rpaint(1, p) == base {
			t.Fatalf("changing the %s kept the key", name)
		}
	}
	if rpaint(1, LinearFill(90, ColorPrimary, color.White)) == rpaint(1, LinearFill(90, ColorAccent, color.White)) {
		t.Fatal("changing a stop's theme colour kept the key")
	}
}

func TestAddTreeRejectsAnImageBorder(t *testing.T) {
	view := NewUI()
	defer view.Close()
	err := view.AddTree(idFlexColumn("panel").Border(1, BitmapFill(paintBitmap(t))))
	if err == nil || !strings.Contains(err.Error(), "border cannot be an image") {
		t.Fatalf("got %v", err)
	}
}

func TestInspectionReportsAnImageBorder(t *testing.T) {
	view := NewUI()
	defer view.Close()
	if err := view.AddTree(idFlexColumn("panel")); err != nil {
		t.Fatal(err)
	}
	w, _ := view.Lookup("panel")
	w.Surface = &SurfaceStyle{Border: BitmapFill(paintBitmap(t))}
	inspected, err := view.InspectElement("panel")
	if err != nil {
		t.Fatal(err)
	}
	if len(inspected.Issues) != 1 || inspected.Issues[0].Code != "surface" || !strings.Contains(inspected.Issues[0].Message, "cannot be an image") {
		t.Fatalf("%+v", inspected.Issues)
	}
}

func TestOverlaysDrawTheirSurfaceAsTheirPanel(t *testing.T) {
	fill := Solid(color.NRGBA{R: 255, A: 255})
	for _, e := range []Element{idSheet("a").Background(fill), idDialog("b").Background(fill), idPopover("c").Background(fill)} {
		w := e.built().Widget
		if !paintsOwnPanel(w) {
			t.Fatalf("%s paints its surface under its scrim", w.Kind)
		}
	}
	if paintsOwnPanel(idFlexColumn("a").Widget) {
		t.Fatal("a flex has no panel of its own")
	}
}
