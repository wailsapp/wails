package stage

import (
	"fmt"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A scene draws a pair above the pages and the pages under it as they move: each frame
// the retained draw keeps must be the frame a full redraw paints, mid-flight, reversed,
// and once it has ended and nothing is moving.
func TestSceneFramesMatchAFullRedrawNative(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t-%gx", dark, scale), func(t *testing.T) { checkSceneNative(t, dark, scale) })
		}
	}
}

func checkSceneNative(t *testing.T, dark bool, scale float64) {
	t.Helper()
	theme := borealis.Light()
	if dark {
		theme = borealis.Dark()
	}
	const w, h = 640, 360
	b, err := gpudraw.New(int(w*scale), int(h*scale), scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, int(w*scale), int(h*scale), scale, theme, b)
	if err != nil {
		b.Close()
		t.Fatal(err)
	}
	defer r.Close()
	app := fluidui.NewUI()
	app.SetSkin(borealis.Skin())
	app.MeasureWidget = r.MeasureWidget
	nav := fluidui.NewNav("home")
	page := func(id, title string, card fluidui.Element, rest ...fluidui.Element) fluidui.Element {
		return fluidui.FlexColumn(append([]fluidui.Element{fluidui.Text(title).ID(id + "-title").FontSize(24).Weight(700), card}, rest...)...).ID(id + "-body").Gap(12).Padding(16)
	}
	pages := fluidui.Pages(nav).ID("pages").
		Scene(fluidui.SceneTransition{Effect: fluidui.TransitionSlide, Angle: 90, Timing: fluidui.Transition{Duration: 1, Easing: fluidui.EaseLinear}}).
		Page("home", page("home", "Good morning", fluidui.Card(fluidui.Text("FluidUI redesign").ID("recent-name")).ID("recent").Width(fluidui.Px(220)).SceneKey("project"),
			fluidui.Text("Visits 1,204").ID("home-only-home"))).
		Page("projects", page("projects", "Projects", fluidui.Card(fluidui.Text("FluidUI redesign").ID("open-name").FontSize(20), fluidui.Text("Eleven screens").ID("open-note")).ID("open").SceneKey("project")))
	if err := app.AddTree(fluidui.FlexColumn(pages).ID("root").Size(w, h)); err != nil {
		t.Fatal(err)
	}
	frame := 0
	draw := func(name string) {
		app.Flush()
		if err := app.Layout(fluidui.Rect{W: w, H: h}); err != nil {
			t.Fatal(err)
		}
		b.BeginFrame()
		r.Clear()
		app.DrawPrepared(r)
		b.EndFrame()
		if x, y, n, steps := b.VerifyFrame(); n != 0 {
			t.Fatalf("%s differs in %d bytes at %d,%d", name, n, x, y)
		} else if steps != 0 {
			t.Logf("%s: %d one-step channels within existing tolerance", name, steps)
		}
		saveEffectFrame(t, b, fmt.Sprintf("scene-dark-%t-%gx-%02d-%s.png", dark, scale, frame, name))
		frame++
	}
	step := func(seconds float64) {
		app.AnimationTime += seconds
		app.StepEffects()
	}
	draw("home")
	nav.Set("projects")
	app.Flush()
	step(0)
	for i := 1; i <= 3; i++ {
		step(.2)
		draw(fmt.Sprintf("forward-%d", i))
	}
	nav.Back()
	app.Flush()
	step(0)
	step(.15)
	draw("reversed")
	step(.15)
	draw("reversed-on")
	step(2)
	step(0)
	draw("ended")
	if app.ScenePlaying("pages") || app.HasPendingTimers() {
		t.Fatal("an ended scene leaves nothing running")
	}
	draw("still")
	t.Logf("verified %d native retained/full frames", frame)
}
