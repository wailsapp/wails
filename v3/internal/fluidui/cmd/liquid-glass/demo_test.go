package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"testing"
)

func demoForTest(t *testing.T, scene string) *glassDemo {
	t.Helper()
	d, err := newGlassDemo(scene, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.close)
	return d
}

func TestSceneNamesAndBackdropShaderCompile(t *testing.T) {
	for _, scene := range []string{"controls", "music", "optics"} {
		d := demoForTest(t, scene)
		if d.scene != scene || d.backdrop == nil {
			t.Fatalf("scene %q was not initialised", scene)
		}
		if d.material.Thickness != 11 || d.material.BevelRadius != 9 {
			t.Fatalf("scene %q lost the optical presets", scene)
		}
	}
	for _, scene := range []string{"", "unknown", "Controls", "music "} {
		if d, err := newGlassDemo(scene, false); err == nil {
			d.close()
			t.Fatalf("invalid scene %q accepted", scene)
		}
	}
}

func TestResponsiveSceneLayoutStaysInsideViewport(t *testing.T) {
	for _, scene := range []string{"controls", "music", "optics"} {
		d := demoForTest(t, scene)
		for _, width := range []float64{640, 859, 860, 1180, 2400} {
			for _, height := range []float64{520, 820, 1600} {
				t.Run(fmt.Sprintf("%s/%.0fx%.0f", scene, width, height), func(t *testing.T) {
					d.width, d.height = width, height
					d.layout()
					viewport := fluidui.Rect{W: width, H: height}
					assertContained(t, "stage", d.stage, viewport)
					assertMaterialControlsSeparated(t, d)
					for id, widget := range d.widgets {
						if widget.Hidden || (widget.Parent != "root" && widget.Parent != "" && d.widgets[widget.Parent].Hidden) {
							continue
						}
						bounds, ok := d.ui.Bounds(id)
						if !ok {
							t.Fatalf("missing bounds for %s", id)
						}
						assertContained(t, id, bounds, viewport)
						if widget.Parent != "root" && widget.Parent != "" {
							parent, _ := d.ui.Bounds(widget.Parent)
							assertContained(t, id+" within parent", bounds, parent)
						}
					}
					if scene == "music" {
						for _, id := range []string{"player", "navigation", "search"} {
							bounds, _ := d.ui.Bounds(id)
							assertContained(t, id+" within stage", bounds, d.stage)
						}
					}
				})
			}
		}
	}
}

func assertMaterialControlsSeparated(t *testing.T, d *glassDemo) {
	t.Helper()
	if d.stage.H < 174 {
		t.Errorf("material controls leave only %.1f logical pixels of scene height", d.stage.H)
	}
	for _, pair := range [][2]string{{"material-study", "reference"}, {"reference", "thickness"}, {"thickness", "saturation"}, {"saturation", "variant"}} {
		above, _ := d.ui.Bounds(pair[0])
		below, _ := d.ui.Bounds(pair[1])
		if above.Y+above.H > below.Y {
			t.Errorf("%s overlaps the %s row", pair[0], pair[1])
		}
	}
	for _, pair := range [][2]string{{"thickness-label", "thickness"}, {"thickness", "bevel-radius-label"}, {"bevel-radius-label", "bevel-radius"}} {
		left, _ := d.ui.Bounds(pair[0])
		right, _ := d.ui.Bounds(pair[1])
		if left.X+left.W > right.X || left.Y != right.Y {
			t.Errorf("%s and %s do not fit side by side", pair[0], pair[1])
		}
	}
}

func assertContained(t *testing.T, name string, child, parent fluidui.Rect) {
	t.Helper()
	const epsilon = 1e-7
	if child.W <= 0 || child.H <= 0 || math.IsNaN(child.X+child.Y+child.W+child.H) || child.X < parent.X-epsilon || child.Y < parent.Y-epsilon || child.X+child.W > parent.X+parent.W+epsilon || child.Y+child.H > parent.Y+parent.H+epsilon {
		t.Errorf("%s bounds %+v escape %+v", name, child, parent)
	}
}

func clickDemo(t *testing.T, d *glassDemo, id string) {
	t.Helper()
	b, ok := d.ui.Bounds(id)
	if !ok {
		t.Fatalf("missing control %s", id)
	}
	x, y := b.X+b.W/2, b.Y+b.H/2
	d.ui.PointerDown(x, y)
	d.ui.PointerUp(x, y)
}

func TestSceneAndMusicControlsUseRealHitTargets(t *testing.T) {
	d := demoForTest(t, "controls")
	clickDemo(t, d, "join")
	if d.separation <= 1 || d.widgets["join"].Text != "Join controls" {
		t.Fatal("join control did not request separated shapes")
	}
	clickDemo(t, d, "scene-music")
	if d.scene != "music" || d.widgets["player"].Hidden || !d.widgets["join"].Hidden {
		t.Fatal("music selection did not switch visible content")
	}
	playing := d.playing
	clickDemo(t, d, "play")
	if d.playing == playing {
		t.Fatal("decorative player icon intercepted the play action")
	}
	for i := 0; i < 4; i++ {
		clickDemo(t, d, fmt.Sprintf("tab-%d", i))
		if d.selected != i {
			t.Fatalf("navigation target %d did not activate", i)
		}
	}
	clickDemo(t, d, "scene-optics")
	if d.scene != "optics" || !d.widgets["player"].Hidden {
		t.Fatal("optics selection retained the music controls")
	}
}

func TestMaterialControlsPropagateWithoutChangingContainerGeometry(t *testing.T) {
	d := demoForTest(t, "music")
	radius := d.widgets["player"].Glass.Radius
	clickDemo(t, d, "variant")
	clickDemo(t, d, "contrast")
	clickDemo(t, d, "animate")
	if !d.animate || d.material.Variant != fluidui.GlassClear || !d.material.ReducedTransparency {
		t.Fatal("material controls did not update the active state")
	}
	for _, id := range []string{"player", "navigation", "search"} {
		options := d.widgets[id].Glass
		if options.Variant != d.material.Variant || options.ReducedTransparency != d.material.ReducedTransparency {
			t.Fatalf("%s retained stale material options", id)
		}
	}
	if d.widgets["player"].Glass.Radius != radius {
		t.Fatal("changing material replaced the container's radius")
	}
}

func TestOpticalSlidersPropagateWithoutChangingShapeOrSaturation(t *testing.T) {
	for _, scene := range []string{"controls", "music", "optics"} {
		d := demoForTest(t, scene)
		d.widgets["saturation"].OnEvent(fluidui.Event{Type: fluidui.Change, Value: .65})
		radius := d.widgets["player"].Glass.Radius
		stage := d.stage
		clickDemo(t, d, "thickness")
		clickDemo(t, d, "bevel-radius")
		if d.material.Thickness == 11 || d.material.BevelRadius == 9 {
			t.Fatalf("%s optical sliders did not receive pointer input", scene)
		}
		if d.material.Saturation == nil || *d.material.Saturation != .65 || d.stage != stage {
			t.Fatalf("%s optical adjustment changed saturation or stage geometry", scene)
		}
		for _, id := range []string{"player", "navigation", "search"} {
			options := d.widgets[id].Glass
			if options.Thickness != d.material.Thickness || options.BevelRadius != d.material.BevelRadius || *options.Saturation != .65 {
				t.Fatalf("%s retained stale optical options in %s", id, scene)
			}
		}
		if d.widgets["player"].Glass.Radius != radius {
			t.Fatalf("%s optical adjustment replaced the container radius", scene)
		}
		if d.widgets["thickness"].Value != d.material.Thickness || d.widgets["bevel-radius"].Value != d.material.BevelRadius {
			t.Fatalf("%s optical labels retained stale values", scene)
		}
	}
}
