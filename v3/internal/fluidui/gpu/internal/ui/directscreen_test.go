package ui

import (
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/atlas"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
)

type directScreenTestGame struct {
	direct                    bool
	offscreens, draws, finals int
}

func (g *directScreenTestGame) DirectScreenRendering() bool { return g.direct }
func (g *directScreenTestGame) NewOffscreenImage(w, h int) *Image {
	g.offscreens++
	return Get().NewImage(w, h, atlas.ImageTypeUnmanaged)
}
func (*directScreenTestGame) NewScreenImage(w, h int) *Image {
	return Get().NewImage(w, h, atlas.ImageTypeScreen)
}
func (*directScreenTestGame) Layout(w, h float64) (float64, float64)      { return w, h }
func (*directScreenTestGame) UpdateInputState(func(*InputState))          {}
func (*directScreenTestGame) Update() error                               { return nil }
func (g *directScreenTestGame) DrawOffscreen() error                      { g.draws++; return nil }
func (g *directScreenTestGame) DrawFinalScreen(float64, float64, float64) { g.finals++ }

type directScreenTestDriver struct{ graphicsdriver.Graphics }

func (*directScreenTestDriver) NeedsClearingScreen() bool { return false }

func TestDirectScreenKeepsPlaceholderAndInputMappingAcrossResize(t *testing.T) {
	game := &directScreenTestGame{direct: true}
	c := newContext(game, false)
	for _, size := range [][2]int{{320, 240}, {501, 377}, {256, 192}, {320, 240}} {
		w, h := size[0], size[1]
		ow, oh, _ := c.layoutGame(float64(w), float64(h), w*2, h*2)
		if ow != w || oh != h || c.offscreen.width != 1 || c.offscreen.height != 1 {
			t.Fatalf("logical %dx%d became %dx%d with backing %dx%d", w, h, ow, oh, c.offscreen.width, c.offscreen.height)
		}
		scale, x, y := c.screenScaleAndOffsets()
		if scale != 2 || x != 0 || y != 0 {
			t.Fatalf("logical viewport transform changed: %g %g %g", scale, x, y)
		}
		x, y = c.clientPositionToLogicalPosition(17.25, 31.75, 2)
		if x != 17.25 || y != 31.75 {
			t.Fatalf("cursor moved: %g %g", x, y)
		}
	}
	if game.offscreens != 1 {
		t.Fatalf("resize allocated %d placeholders", game.offscreens)
	}
	c.layoutGame(400, 300, 501, 375)
	scale, x, y := c.screenScaleAndOffsets()
	if scale != 1.25 || x != 0 || y != 0 {
		t.Fatalf("fractional viewport transform: %g %g %g", scale, x, y)
	}
	cx, cy := c.logicalPositionToClientPosition(17.25, 31.75, 1.25)
	x, y = c.clientPositionToLogicalPosition(cx, cy, 1.25)
	if math.Abs(x-17.25) > 1e-9 || math.Abs(y-31.75) > 1e-9 {
		t.Fatalf("input/IME round trip: %g %g", x, y)
	}
}

func TestDirectScreenAlwaysAnchorsRenderingAndInputTopLeft(t *testing.T) {
	for _, size := range [][2]int{{641, 480}, {639, 480}, {640, 481}, {640, 479}, {800, 480}, {640, 600}} {
		for _, direct := range []bool{false, true} {
			c := context{directScreen: direct, screenWidth: size[0], screenHeight: size[1], offscreenWidth: 640, offscreenHeight: 480}
			scale, x, y := c.screenScaleAndOffsets()
			if direct {
				if x != 0 || y != 0 {
					t.Fatalf("direct viewport %v moved origin to (%g,%g)", size, x, y)
				}
				px, py := c.clientPositionToLogicalPosition(0, 0, 1)
				ix, iy := c.logicalPositionToClientPosition(0, 0, 1)
				if px != 0 || py != 0 || ix != 0 || iy != 0 {
					t.Fatalf("input/IME origin moved: %g,%g / %g,%g", px, py, ix, iy)
				}
			} else if x != (float64(size[0])-640*scale)/2 || y != (float64(size[1])-480*scale)/2 {
				t.Fatalf("ordinary game centering changed: %v offset=(%g,%g)", size, x, y)
			}
		}
	}
}

func TestDirectScreenPresentsWithoutOffscreenWritesOrClears(t *testing.T) {
	u := Get()
	previous := u.IsScreenClearedEveryFrame()
	defer u.SetScreenClearedEveryFrame(previous)
	u.SetScreenClearedEveryFrame(false)
	for _, direct := range []bool{false, true} {
		game := &directScreenTestGame{direct: direct}
		c := newContext(game, false)
		for frame := range 12 {
			c.layoutGame(float64(320+frame), 240, 640+frame*2, 480)
			present, err := c.drawGame(&directScreenTestDriver{}, u, false)
			if err != nil || present != direct {
				t.Fatalf("direct=%t frame=%d: present=%t err=%v", direct, frame, present, err)
			}
		}
		if direct && (game.draws != 12 || game.finals != 12 || game.offscreens != 1) {
			t.Fatalf("direct lifecycle: %+v", game)
		}
		if !direct && (game.finals != 0 || game.offscreens != 12) {
			t.Fatalf("ordinary lifecycle changed: %+v", game)
		}
	}
}
