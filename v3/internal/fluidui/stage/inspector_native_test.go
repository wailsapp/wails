package stage

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/transitioneditor"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestInspectorNativeViewsAndRetainedFrames(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t-%gx", dark, scale), func(t *testing.T) {
				app := fluidui.NewUI()
				app.SetSkin(borealis.Skin())
				theme := borealis.Light()
				if dark {
					theme = borealis.Dark()
				}
				calls := 0
				input := fluidui.NewInput(fluidui.InputProps{Value: "FluidUI"}).ID("project-name")
				panel := fluidui.NewCard(fluidui.CardProps{Title: "Project settings", Description: "Live controls · shared native engine"}, input, fluidui.NewButton("Save project", fluidui.ButtonProps{OnClick: func() { calls++ }}).ID("save")).ID("project").WithFlex(fluidui.FlexStyle{Grow: 1, Padding: fluidui.AllEdges(24), Gap: 12, Direction: fluidui.Column}).WithSource(fluidui.SourceLocation{File: "app/project.go", Line: 42})
				editor := transitioneditor.New("inspector", transitioneditor.Options{Animations: true, Theme: func() fluidui.Theme { return theme }, Performance: func() transitioneditor.PerformanceSnapshot {
					return transitioneditor.PerformanceSnapshot{Device: "Native renderer test", Draws: 42, Full: 4, Partial: 16, Retained: 22, DrawP50: 100 * time.Microsecond}
				}})
				sidebar := fluidui.ScrollArea(editor.Element()).ID("inspector-scroll").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(380), Height: fluidui.Percent(100), NoShrink: true})
				root := fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}, panel, sidebar).ID("root")
				if err := app.AddTree(root); err != nil {
					t.Fatal(err)
				}
				if err := editor.Attach(app, ""); err != nil {
					t.Fatal(err)
				}
				b, err := gpudraw.New(int(1000*scale), int(900*scale), scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, int(1000*scale), int(900*scale), scale, theme, b)
				if err != nil {
					b.Close()
					t.Fatal(err)
				}
				defer r.Close()
				app.MeasureWidget, app.MeasureTextBaseline = r.MeasureWidget, r.MeasureTextBaseline
				for frame := 0; frame < 42; frame++ {
					app.Update(time.Duration(frame) * time.Second / 60)
					if err := app.Layout(fluidui.Rect{W: 1000, H: 900}); err != nil {
						t.Fatal(err)
					}
					switch frame {
					case 0:
						editor.SetTarget("project-name")
						editor.SetView("computed")
					case 4:
						if err := editor.BeginPicking(); err != nil {
							t.Fatal(err)
						}
						bounds, _ := app.Bounds("save")
						x, y := bounds.X+10, bounds.Y+10
						app.PointerMove(x, y)
						app.PointerDown(x, y)
						app.PointerUp(x, y)
						snapshot, err := editor.Inspection()
						if err != nil || snapshot.ID != "save" || calls != 0 {
							t.Fatal("pick activated control or selected wrong element", snapshot, err, calls)
						}
					case 7:
						editor.SetView("properties")
						if err := editor.SetProperty("radius", "12"); err != nil {
							t.Fatal(err)
						}
					case 11:
						editor.SetView("source")
					case 15:
						editor.SetView("hierarchy")
						editor.FilterHierarchy("project-name")
					case 19:
						editor.FilterHierarchy("")
					case 23:
						editor.SetView("performance")
					case 27:
						editor.SetView("issues")
					case 31:
						editor.SetView("transitions")
					case 35:
						editor.SetView("computed")
						app.SetTextScale(1.25)
						r.SetTextScale(1.25)
					}
					if err := app.Layout(fluidui.Rect{W: 1000, H: 900}); err != nil {
						t.Fatal(err)
					}
					editing := editor.View() == "properties" || editor.View() == "transitions"
					if app.Visible("inspector-morph") != editing {
						t.Fatal("morph controls obscured inspection view", editor.View())
					}
					b.BeginFrame()
					r.Clear()
					app.DrawPrepared(r)
					b.EndFrame()
					if x, y, n, _ := b.VerifyFrame(); n != 0 {
						t.Fatalf("frame%d mismatch%d bytes at%d,%d", frame, n, x, y)
					}
					if frame == 2 || frame == 12 || frame == 16 || frame == 24 || frame == 40 {
						saveEffectFrame(t, b, fmt.Sprintf("inspector-dark-%t-%gx-%d.png", dark, scale, frame))
					}
				}
			})
		}
	}
}
