package gpu

import "testing"

type directCaptureTestGame struct{ enabled bool }

func (*directCaptureTestGame) Update() error                             { return nil }
func (*directCaptureTestGame) Draw(*Image)                               {}
func (*directCaptureTestGame) Layout(int, int) (int, int)                { return 10, 10 }
func (*directCaptureTestGame) DrawFinalScreen(FinalScreen, *Image, GeoM) {}
func (g *directCaptureTestGame) DrawDirectlyToScreen() bool              { return g.enabled }

func TestDirectScreenRejectsCaptureWithoutReadback(t *testing.T) {
	for _, internal := range []bool{false, true} {
		g := newGameForUI(&directCaptureTestGame{enabled: true}, false)
		// The offscreen remains nil: any accidental screenshot attempt would
		// dereference it. Unsupported direct capture must fail before reading.
		g.imageDumper.toTakeScreenshot = !internal
		g.imageDumper.toDumpInternalImages = internal
		if err := g.dumpFrame(); err == nil {
			t.Fatal("direct capture silently succeeded")
		}
		if g.imageDumper.toTakeScreenshot || g.imageDumper.toDumpInternalImages {
			t.Fatal("capture request was not consumed")
		}
		if err := g.dumpFrame(); err != nil {
			t.Fatalf("ordinary direct frame rejected: %v", err)
		}
	}
}

func TestDirectScreenOptOutRetainsOrdinaryFrame(t *testing.T) {
	g := newGameForUI(&directCaptureTestGame{}, false)
	if g.DirectScreenRendering() {
		t.Fatal("false opt-in enabled direct rendering")
	}
	if err := g.dumpFrame(); err != nil {
		t.Fatal(err)
	}
}
