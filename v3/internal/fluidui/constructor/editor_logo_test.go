package constructor

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestTheLogoComesFromTheFile(t *testing.T) {
	shapes, err := parseLogo()
	if err != nil {
		t.Fatal(err)
	}
	if len(shapes) != 12 {
		t.Fatalf("%d shapes", len(shapes))
	}
	for i, shape := range shapes {
		if shape.path.Length() <= 0 || shape.stroke <= 0 {
			t.Fatalf("shape %d is empty: %+v", i, shape.stroke)
		}
	}
}

func TestCubicBezierIsCSS(t *testing.T) {
	linear := cubicBezier(0, 0, 1, 1)
	if got := linear(.3); math.Abs(got-.3) > 1e-3 {
		t.Fatalf("linear(.3) = %v", got)
	}
	// ease-out, from the CSS definition's published values.
	if got := logoEaseOut(.5); math.Abs(got-.6840) > 1e-2 {
		t.Fatalf("ease-out(.5) = %v", got)
	}
	if logoEaseOut(0) != 0 || logoEaseOut(1) != 1 {
		t.Fatal("a curve starts at 0 and ends at 1")
	}
}

func TestTheGlowsEndWhenTheLogoDoes(t *testing.T) {
	last := logoLetterGlows[len(logoLetterGlows)-1] + logoLetterBloomTime
	if math.Abs(last-logoDone) > 1e-9 {
		t.Fatalf("the last glow ends at %v, and the logo at %v", last, logoDone)
	}
	if got := logoBloom(logoDone, logoLetterGlows[4], logoLetterBloomTime); got > 1e-9 {
		t.Fatalf("still glowing: %v", got)
	}
	if got := logoBloom(logoBloomDelay+.3*logoBloomTime, logoBloomDelay, logoBloomTime); math.Abs(got-.8) > 1e-6 {
		t.Fatalf("the peak is %v", got)
	}
}

func TestACometComesAndGoes(t *testing.T) {
	if logoComet(0) != 0 || logoComet(1) != 0 || logoComet(.5) != 1 {
		t.Fatal(logoComet(0), logoComet(.5), logoComet(1))
	}
}

func TestTheLettersTakeTheThemesInk(t *testing.T) {
	ink := color.NRGBA{20, 20, 30, 255}
	art, err := buildLogo(120, 40, false, ink)
	if err != nil {
		t.Fatal(err)
	}
	if art.logo == nil || art.beam == nil || art.edge == nil || art.markGlow == nil || len(art.letterGlow) != 5 {
		t.Fatalf("%+v", art)
	}
	if art.ink != ink {
		t.Fatal("the ink is not the theme's")
	}
}

func TestTheLogoStopsAskingForFrames(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	if e.logoPlaying() {
		t.Fatal("the logo plays with no host asking")
	}
	e.PlayLogo()
	if !e.logoPlaying() {
		t.Fatal("the logo does not play when asked")
	}
	if e.NextTick() > time.Second/30 && e.NextTick() >= 0 {
		t.Fatalf("it waits %v while playing", e.NextTick())
	}
	e.logoClock = logoDone
	e.logoLast = time.Now()
	if e.logoPlaying() {
		t.Fatal("it is still playing after 4 seconds")
	}
	e.FollowFiles = false
	if got := e.NextTick(); got >= 0 && got < time.Second/2 {
		t.Fatalf("settled, it still wakes every %v", got)
	}
	if e.Tick() && e.logoPlaying() {
		t.Fatal("settled, it still has something to draw")
	}
}

func TestReducedMotionGoesStraightToTheEnd(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	e.PlayLogo()
	e.UI.ReducedMotion = true
	if e.logoPlaying() {
		t.Fatal("it plays with reduced motion")
	}
	if got := e.logoTime(); got != logoDone {
		t.Fatalf("it shows the moment %v", got)
	}
}

func TestAHeldLogoIsStill(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	e.PlayLogo()
	e.HoldLogo(1.6)
	if e.logoPlaying() || e.logoTime() != 1.6 {
		t.Fatalf("held at %v", e.logoTime())
	}
}

// The window reaches the screen some way after its first frame: on real Metal, between
// a half and a whole second after. The logo has to start when it can be seen.
func TestAStallDelaysTheLogoInsteadOfSkippingIt(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	e.PlayLogo()
	if got := e.logoTime(); got != 0 {
		t.Fatalf("it starts at %v", got)
	}
	e.logoLast = time.Now().Add(-time.Second)
	if got := e.logoTime(); got > logoLongestStep+.01 {
		t.Fatalf("a second's stall moved it on to %v", got)
	}
	if !e.logoPlaying() {
		t.Fatal("a stall ended it")
	}
}

func TestSlowFramesKeepTheLogoInRealTime(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	e.PlayLogo()
	e.logoTime()
	for range 5 {
		e.logoLast = e.logoLast.Add(-90 * time.Millisecond)
		e.logoTime()
	}
	if e.logoClock < .44 {
		t.Fatalf("five frames of 90ms came to %v", e.logoClock)
	}
}

func TestATracedCurveHasOnePointAPixel(t *testing.T) {
	var curve [][2]float64
	for i := range 41 {
		curve = append(curve, [2]float64{float64(i) * .25, 0})
	}
	same := func(x, y float64) (float64, float64) { return x, y }
	got := onePerPixel(curve, same, 1)
	if len(got) != 11 {
		t.Fatalf("10 pixels of line came to %d points", len(got))
	}
	if got[0] != curve[0] || got[len(got)-1] != curve[len(curve)-1] {
		t.Fatalf("the ends moved: %v to %v", got[0], got[len(got)-1])
	}
	if got := onePerPixel(curve[:2], same, 1); len(got) != 2 {
		t.Fatalf("a short line lost an end: %v", got)
	}
}
