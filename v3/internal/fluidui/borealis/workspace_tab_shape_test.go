package borealis

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
	"testing"
)

func TestWorkspaceTabShapeKeepsCurvedFeetAndVerticalSides(t *testing.T) {
	b := fluidui.Rect{X: 10, Y: 20, W: 160, H: 32}
	points := workspaceTabOutline(b)
	if points[0] != [2]float64{b.X, b.Y + b.H} || points[len(points)-1] != [2]float64{b.X + b.W, b.Y + b.H} {
		t.Fatal("tab feet no longer meet the document baseline")
	}
	vertical := 0
	for i := 1; i < len(points); i++ {
		a, z := points[i-1], points[i]
		if a[0] == z[0] && math.Abs(a[1]-z[1]) > b.H/3 {
			vertical++
		}
	}
	if vertical != 2 {
		t.Fatal("document sides became slanted instead of having curved shoulders")
	}
	for i, point := range points {
		mirror := points[len(points)-1-i]
		if math.Abs(point[0]+mirror[0]-(2*b.X+b.W)) > 1e-9 || math.Abs(point[1]-mirror[1]) > 1e-9 {
			t.Fatal("tab shoulders are asymmetric")
		}
	}
}

func TestWorkspaceTabShapeStaysInsideNarrowBounds(t *testing.T) {
	for _, width := range []float64{.1, 2, 8, 38, 160} {
		for _, height := range []float64{.1, 2, 10, 32} {
			b := fluidui.Rect{X: 5, Y: 7, W: width, H: height}
			points := workspaceTabOutline(b)
			if len(points) < 3 {
				t.Fatal("positive tab bounds produced no outline")
			}
			for _, point := range points {
				if point[0] < b.X-1e-9 || point[0] > b.X+b.W+1e-9 || point[1] < b.Y-1e-9 || point[1] > b.Y+b.H+1e-9 {
					t.Fatalf("tab shoulder escaped narrow bounds %+v: %+v", b, point)
				}
			}
		}
	}
	for _, bounds := range []fluidui.Rect{{W: 0, H: 32}, {W: 32, H: -1}, {W: math.NaN(), H: 32}, {W: 32, H: math.Inf(1)}} {
		if len(workspaceTabOutline(bounds)) != 0 {
			t.Fatal("degenerate tab bounds produced an outline")
		}
	}
}

func TestALeadingTabRisesFromTheEdge(t *testing.T) {
	b := fluidui.Rect{X: 10, Y: 5, W: 90, H: 30}
	points := tabOutline(b, true)
	if len(points) == 0 {
		t.Fatal("no outline")
	}
	for _, point := range points[:2] {
		if point[0] != b.X {
			t.Fatalf("it starts at %v, not on the edge at %v", point, b.X)
		}
	}
	if tabOutline(b, false)[1][0] == b.X {
		t.Fatal("an ordinary tab lost its foot")
	}
}

// The strip is a step away from the card a chosen tab is made of, in both looks.
func TestTheStripIsToldFromTheTabOnIt(t *testing.T) {
	distance := func(a, b color.NRGBA) int {
		d := func(x, y uint8) int { return max(int(x), int(y)) - min(int(x), int(y)) }
		return max(d(a.R, b.R), d(a.G, b.G), d(a.B, b.B))
	}
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		if got := distance(workspaceStrip(theme), theme.Card); got < 8 {
			t.Fatalf("dark %v: the strip %v is %d levels from the card %v", theme.Dark, workspaceStrip(theme), got, theme.Card)
		}
	}
}
