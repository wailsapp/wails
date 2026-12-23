package fluidui

import (
	"image/color"
	"reflect"
	"testing"
	"unicode/utf8"
)

type styledTextRecord struct {
	label     string
	family    FontFamily
	direction Direction
}

type styledRecordingGPU struct {
	recordingGPU
	family    FontFamily
	direction Direction
	text      []styledTextRecord
}

func (g *styledRecordingGPU) WithFontFamily(family FontFamily, draw func()) {
	previous := g.family
	g.family = family
	defer func() { g.family = previous }()
	draw()
}

func (g *styledRecordingGPU) WithTextDirection(direction Direction, draw func()) {
	previous := g.direction
	g.direction = direction
	defer func() { g.direction = previous }()
	draw()
}

func (g *styledRecordingGPU) Measure(label string, size float64, weight int) (float64, float64) {
	if g.family == MonospaceFont {
		return float64(utf8.RuneCountInString(label)) * 10, 20
	}
	return g.recordingGPU.Measure(label, size, weight)
}

func (g *styledRecordingGPU) Text(bounds Rect, label string, size float64, weight int, c color.Color, center bool, tracking float64) {
	g.text = append(g.text, styledTextRecord{label, g.family, g.direction})
	g.recordingGPU.Text(bounds, label, size, weight, c, center, tracking)
}

func TestDirectionInheritsWithoutMutatingCallerStyles(t *testing.T) {
	ui := NewUI()
	style := FlexStyle{Direction: Row, Width: Px(200), Height: Px(40), Padding: Edges{Left: 8, Right: 24}, Gap: 6}
	row := idNewFlex("row", style,
		idButton("first", "First").Width(Px(50)),
		idButton("second", "Second").Width(Px(50)))
	before := row.Widget.Flex
	nested := idNewDirection("ltr", LeftToRight, idNewFlex("ltr-row", style,
		idButton("ltr-first", "First").Width(Px(50)),
		idButton("ltr-second", "Second").Width(Px(50))))
	root := idNewDirection("rtl", RightToLeft, row, nested).WithBounds(Rect{W: 240, H: 200})
	if row.Widget.Flex != before || !reflect.DeepEqual(*before, style) {
		t.Fatal("direction constructor modified caller-owned layout")
	}
	if err := ui.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	if ui.byID["first"].Bounds.X <= ui.byID["second"].Bounds.X {
		t.Fatal("RTL subtree did not reverse the row's visual flow")
	}
	if ui.byID["ltr-first"].Bounds.X >= ui.byID["ltr-second"].Bounds.X {
		t.Fatal("nested LTR container did not override inherited direction")
	}
	if row.Widget.Flex != before || !reflect.DeepEqual(*before, style) {
		t.Fatal("direction layout rewrote caller-owned style")
	}
	if effective := flexStyle(row.Widget); effective.Padding.Left != style.Padding.Right || effective.Padding.Right != style.Padding.Left {
		t.Fatal("logical inline padding did not mirror")
	}
}

func TestTypographyUsesSameFontForWrappingAndGPUText(t *testing.T) {
	ui := NewUI()
	code := idNewTypography("code", "iiii WWWW", TypographyProps{Style: CodeBlock}).Width(Px(90))
	root := idNewDirection("rtl", RightToLeft, code).WithBounds(Rect{W: 240, H: 200})
	plain := idText("plain", "outside").WithBounds(Rect{Y: 210, W: 200, H: 24})
	if err := ui.AddTree(root, plain); err != nil {
		t.Fatal(err)
	}
	gpu := &styledRecordingGPU{recordingGPU: recordingGPU{width: 400, height: 300, scale: 1, opacity: 1}}
	r, err := newGPURenderer(400, 300, 1, NeutralDark(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ui.MeasureWidget = r.MeasureWidget
	if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	if code.Widget.Bounds.H != 76 {
		t.Fatalf("code wrap height=%g, want two Ioskeley Mono Term lines plus padding (76)", code.Widget.Bounds.H)
	}
	ui.Draw(r)
	want := []styledTextRecord{{"iiii ", MonospaceFont, RightToLeft}, {"WWWW", MonospaceFont, RightToLeft}, {"outside", SansFont, LeftToRight}}
	if !reflect.DeepEqual(gpu.text, want) {
		t.Fatalf("text context or wrapped runs differ: %#v", gpu.text)
	}
	if gpu.family != "" || gpu.direction != "" || r.textFamily != "" || r.textDirection != "" {
		t.Fatal("text style escaped its widget subtree")
	}
}

func TestTypographyAndDirectionRejectUnknownStyles(t *testing.T) {
	for _, element := range []Element{
		idNewTypography("text", "hello", TypographyProps{Style: "unknown"}),
		idNewDirection("direction", "sideways"),
		idText("font", "hello").WithFontFamily("unavailable"),
	} {
		ui := NewUI()
		if err := ui.AddTree(element); err == nil || len(ui.widgets) != 0 {
			t.Fatalf("invalid text context was accepted: %q %v", element.Widget.ID, err)
		}
	}
}
