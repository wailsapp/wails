package gpu

import "fmt"

// DirectScreenDrawer explicitly opts into presentation without an intermediate
// logical-size image. This is a local FluidUI extension to Ebitengine.
//
// When DrawDirectlyToScreen returns true, Draw and DrawFinalScreen receive the
// same unused 1x1 offscreen image for the entire run. Draw must render into its
// own images and DrawFinalScreen must present those images. Layout still returns
// the current logical viewport; geoM, cursor coordinates, and IME coordinates
// continue to use that viewport, never the placeholder's dimensions.
// Presentation and input are anchored at the top-left, with no letterbox
// centering. Any aspect-ratio padding stays at the right and bottom edges.
//
// Every completed Draw is presented even with SetScreenClearedEveryFrame(false).
// The choice must remain constant for a RunGame call. Built-in screenshot and
// internal-image hotkeys return an explicit error rather than reading back the
// direct renderer or silently saving the unused placeholder.
type DirectScreenDrawer interface {
	FinalScreenDrawer
	DrawDirectlyToScreen() bool
}

func (g *gameForUI) DirectScreenRendering() bool {
	d, ok := g.game.(DirectScreenDrawer)
	return ok && d.DrawDirectlyToScreen()
}

func (g *gameForUI) dumpFrame() error {
	if g.DirectScreenRendering() {
		if g.imageDumper.toTakeScreenshot || g.imageDumper.toDumpInternalImages {
			g.imageDumper.toTakeScreenshot = false
			g.imageDumper.toDumpInternalImages = false
			return fmt.Errorf("ebiten: screenshot and internal-image hotkeys are unsupported with direct screen rendering")
		}
		return nil
	}
	return g.imageDumper.dump(g.offscreen, g.transparent)
}
