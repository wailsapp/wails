package fluidui

import (
	"image/color"
	"math"
	"testing"
)

func TestVectorPathReadsCompactNumbers(t *testing.T) {
	// As an optimiser writes them: no separators where a sign or a dot will do.
	path, err := ParseVectorPath("m.883-.081-.762.162.135-.144z")
	if err != nil {
		t.Fatal(err)
	}
	if len(path.loops) != 1 || len(path.loops[0]) != 3 {
		t.Fatalf("%+v", path)
	}
	want := [][2]float64{{.883, -.081}, {.121, .081}, {.256, -.063}}
	for i, point := range path.loops[0] {
		if math.Abs(point[0]-want[i][0]) > 1e-9 || math.Abs(point[1]-want[i][1]) > 1e-9 {
			t.Fatalf("point %d is %v", i, point)
		}
	}
}

func TestVectorPathFollowsEveryCommand(t *testing.T) {
	path, err := ParseVectorPath("M0 0H10V10L5 10Zm20 0h10v10z M0 20C0 30 10 30 10 20S20 10 20 20Q25 30 30 20T40 20")
	if err != nil {
		t.Fatal(err)
	}
	if len(path.loops) != 3 || !path.closed[0] || !path.closed[1] || path.closed[2] {
		t.Fatalf("%d loops, closed %v", len(path.loops), path.closed)
	}
	last := path.loops[2][len(path.loops[2])-1]
	if math.Abs(last[0]-40) > 1e-9 || math.Abs(last[1]-20) > 1e-9 {
		t.Fatalf("it ended at %v", last)
	}
	// After Z, a relative move starts from where the shape began.
	if got := path.loops[1][0]; got != [2]float64{20, 0} {
		t.Fatalf("the second shape starts at %v", got)
	}
}

func TestVectorPathRefusesWhatItCannotDraw(t *testing.T) {
	for _, data := range []string{"M0 0A5 5 0 0 2 10 10", "M0 0A5 5 0 0", "12 34", "M0"} {
		if _, err := ParseVectorPath(data); err == nil {
			t.Fatalf("%q was taken", data)
		}
	}
}

func TestVectorArcFullCircleHasTheRightLength(t *testing.T) {
	path, err := ParseVectorPath("M0 10A10 10 0 1 1 20 10A10 10 0 1 1 0 10Z")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := path.Length(), 2*math.Pi*10; math.Abs(got-want)/want > .01 {
		t.Fatalf("length %v, want %v", got, want)
	}
}

func TestVectorArcSweepFlagPicksTheSide(t *testing.T) {
	near := func(point [2]float64, x, y float64) bool {
		return math.Abs(point[0]-x) < 1e-6 && math.Abs(point[1]-y) < 1e-6
	}
	// Both arcs run from (10, 0) to (0, 10). With the sweep flag the angle grows, so it
	// goes around the centre at (0, 0); without it, around the one at (10, 10).
	for _, test := range []struct {
		data string
		x, y float64
	}{
		{"M10 0A10 10 0 0 1 0 10", 10 * math.Sqrt2 / 2, 10 * math.Sqrt2 / 2},
		{"M10 0A10 10 0 0 0 0 10", 10 - 10*math.Sqrt2/2, 10 - 10*math.Sqrt2/2},
	} {
		path, err := ParseVectorPath(test.data)
		if err != nil {
			t.Fatal(err)
		}
		loop := path.loops[0]
		if len(loop) != flattenSteps+1 || !near(loop[len(loop)/2], test.x, test.y) || !near(loop[len(loop)-1], 0, 10) {
			t.Fatalf("%q went through %v", test.data, loop[len(loop)/2])
		}
	}
}

func TestVectorArcReadsPackedFlags(t *testing.T) {
	packed, err := ParseVectorPath("M0 0a10 10 0 012 2")
	if err != nil {
		t.Fatal(err)
	}
	spaced, err := ParseVectorPath("M0 0a10 10 0 0 1 2 2")
	if err != nil {
		t.Fatal(err)
	}
	if len(packed.loops) != 1 || len(packed.loops[0]) < 3 || len(packed.loops[0]) != len(spaced.loops[0]) {
		t.Fatalf("%v", packed.loops)
	}
	if last := packed.loops[0][len(packed.loops[0])-1]; last != [2]float64{2, 2} {
		t.Fatalf("it ended at %v", last)
	}
}

func TestVectorArcWithNoRadiusIsALine(t *testing.T) {
	for _, data := range []string{"M0 0A0 5 0 0 1 10 10", "M0 0A5 0 0 1 1 10 10"} {
		path, err := ParseVectorPath(data)
		if err != nil {
			t.Fatal(err)
		}
		if want := [][2]float64{{0, 0}, {10, 10}}; len(path.loops) != 1 || len(path.loops[0]) != 2 || path.loops[0][1] != want[1] {
			t.Fatalf("%q is %v", data, path.loops)
		}
	}
	// Where it starts is where it ends: nothing to draw.
	path, err := ParseVectorPath("M3 3A5 5 0 0 1 3 3L9 9")
	if err != nil || len(path.loops[0]) != 2 {
		t.Fatalf("%v, %v", path.loops, err)
	}
}

func TestVectorArcRelativeAndScaledRadii(t *testing.T) {
	path, err := ParseVectorPath("M10 10a1 1 0 0 1 20 0")
	if err != nil {
		t.Fatal(err)
	}
	loop := path.loops[0]
	// Radii too small grow to a half circle of radius 10 around (20, 10).
	if last := loop[len(loop)-1]; last != [2]float64{30, 10} {
		t.Fatalf("it ended at %v", last)
	}
	if top := loop[len(loop)/2]; math.Abs(top[0]-20) > 1e-6 || math.Abs(top[1]-0) > 1e-6 {
		t.Fatalf("the middle is %v", top)
	}
	// A turn of the x-axis rotation does not move a circle.
	rotated, err := ParseVectorPath("M10 10a10 10 45 0 1 20 0")
	if err != nil {
		t.Fatal(err)
	}
	if mid := rotated.loops[0][len(rotated.loops[0])/2]; math.Abs(mid[0]-20) > 1e-6 || math.Abs(mid[1]) > 1e-6 {
		t.Fatalf("the middle is %v", mid)
	}
}

func TestVectorMatrixIsWhatSVGMeans(t *testing.T) {
	path, _ := ParseVectorPath("M1 2L3 4")
	moved := path.Transform(VectorMatrix{2, 0, 0, 3, 10, 20})
	if moved.loops[0][0] != [2]float64{12, 26} || moved.loops[0][1] != [2]float64{16, 32} {
		t.Fatalf("%v", moved.loops[0])
	}
	skew := path.Transform(VectorMatrix{0, 1, -1, 0, 0, 0})
	if skew.loops[0][0] != [2]float64{-2, 1} {
		t.Fatalf("%v", skew.loops[0][0])
	}
	if path.loops[0][0] != [2]float64{1, 2} {
		t.Fatal("the original moved")
	}
}

func TestPortionWalksTheOutlineByItsLength(t *testing.T) {
	path, _ := ParseVectorPath("M0 0H10V10H0Z")
	if got := path.Length(); got != 40 {
		t.Fatalf("length %v", got)
	}
	parts := path.Portion(.125, .375) // from halfway along the top to halfway down the side
	if len(parts) != 1 {
		t.Fatalf("%v", parts)
	}
	want := [][2]float64{{5, 0}, {10, 0}, {10, 5}}
	if len(parts[0]) != len(want) {
		t.Fatalf("%v", parts[0])
	}
	for i, point := range parts[0] {
		if point != want[i] {
			t.Fatalf("%v", parts[0])
		}
	}
	if path.Portion(.5, .5) != nil || path.Portion(.9, .1) != nil {
		t.Fatal("nothing should draw nothing")
	}
	if all := path.Portion(-1, 2); len(all) != 1 || loopLength(all[0]) != 40 {
		t.Fatalf("all of it is %v", all)
	}
}

func TestRasterizeFillsByTheRuleAsked(t *testing.T) {
	// A square inside a square, running the same way.
	path, _ := ParseVectorPath("M0 0H30V30H0ZM10 10H20V20H10Z")
	red := color.NRGBA{255, 0, 0, 255}
	view := Rect{W: 30, H: 30}
	nonzero, err := RasterizeVector(30, 30, view, 0, VectorLayer{Path: path, Color: red})
	if err != nil {
		t.Fatal(err)
	}
	evenodd, err := RasterizeVector(30, 30, view, 0, VectorLayer{Path: path, Color: red, EvenOdd: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := bitmapAt(nonzero, 15, 15); got.A != 255 {
		t.Fatalf("nonzero left a hole: %v", got)
	}
	if got := bitmapAt(evenodd, 15, 15); got.A != 0 {
		t.Fatalf("even-odd filled the hole: %v", got)
	}
	if got := bitmapAt(evenodd, 5, 5); got != red {
		t.Fatalf("even-odd lost the ring: %v", got)
	}
	// Running the other way, a hole is a hole by either rule.
	hole, _ := ParseVectorPath("M0 0H30V30H0ZM10 10V20H20V10Z")
	opposite, err := RasterizeVector(30, 30, view, 0, VectorLayer{Path: hole, Color: red})
	if err != nil {
		t.Fatal(err)
	}
	if got := bitmapAt(opposite, 15, 15); got.A != 0 {
		t.Fatalf("the opposite winding filled: %v", got)
	}
}

func TestRasterizeHasSoftEdgesAndGradients(t *testing.T) {
	half, _ := ParseVectorPath("M0 0H10.5V10H0Z")
	soft, err := RasterizeVector(20, 10, Rect{W: 20, H: 10}, 0, VectorLayer{Path: half, Color: color.NRGBA{0, 0, 0, 255}})
	if err != nil {
		t.Fatal(err)
	}
	if a := bitmapAt(soft, 10, 5).A; a < 120 || a > 135 {
		t.Fatalf("half a pixel is %d of 255", a)
	}
	square, _ := ParseVectorPath("M0 0H100V10H0Z")
	gradient := VectorGradient{X1: 0, X2: 100, Stops: []VectorStop{{0, color.NRGBA{255, 0, 0, 255}}, {1, color.NRGBA{0, 0, 255, 255}}}}
	painted, err := RasterizeVector(100, 10, Rect{W: 100, H: 10}, 0, VectorLayer{Path: square, Gradient: &gradient})
	if err != nil {
		t.Fatal(err)
	}
	if left, right := bitmapAt(painted, 2, 5), bitmapAt(painted, 97, 5); left.R < 240 || right.B < 240 {
		t.Fatalf("%v to %v", left, right)
	}
	if mid := bitmapAt(painted, 50, 5); mid.R < 110 || mid.R > 140 || mid.B < 110 || mid.B > 140 {
		t.Fatalf("the middle is %v", mid)
	}
}

func TestAGradientFollowsItsPath(t *testing.T) {
	g := VectorGradient{X1: 0, X2: 1}.Transform(VectorMatrix{100, 0, 0, 100, 10, 0})
	if g.X1 != 10 || g.X2 != 110 {
		t.Fatalf("%+v", g)
	}
}

func TestBlurSpreadsAndKeepsTheInk(t *testing.T) {
	dot, _ := ParseVectorPath("M45 45H55V55H45Z")
	white := color.NRGBA{255, 255, 255, 255}
	sharp, err := RasterizeVector(100, 100, Rect{W: 100, H: 100}, 0, VectorLayer{Path: dot, Color: white})
	if err != nil {
		t.Fatal(err)
	}
	soft, err := RasterizeVector(100, 100, Rect{W: 100, H: 100}, 6, VectorLayer{Path: dot, Color: white})
	if err != nil {
		t.Fatal(err)
	}
	if bitmapAt(sharp, 35, 50).A != 0 || bitmapAt(soft, 35, 50).A == 0 {
		t.Fatal("the blur did not spread")
	}
	if bitmapAt(soft, 50, 50).A >= 255 {
		t.Fatal("the blur left the middle solid")
	}
	total := func(b *Bitmap) (sum float64) {
		for y := range 100 {
			for x := range 100 {
				sum += float64(bitmapAt(b, x, y).A)
			}
		}
		return sum
	}
	if a, b := total(sharp), total(soft); math.Abs(a-b)/a > .03 {
		t.Fatalf("ink went from %v to %v", a, b)
	}
}

func bitmapAt(b *Bitmap, x, y int) color.NRGBA {
	return color.NRGBAModel.Convert(b.pixels.At(x, y)).(color.NRGBA)
}
