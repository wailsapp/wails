package fluidui

import "testing"

func TestSelectionIndicatorSnapsOnViewportResize(t *testing.T) {
	for _, mode := range []string{"builtin", "owned-skin", "custom-control"} {
		t.Run(mode, func(t *testing.T) {
			ui := NewUI()
			ui.Motion = &MotionTheme{Control: Transition{Duration: .12}, Selection: Transition{Duration: .16}}
			tabs := idNewTabs("tabs", TabsProps{Value: "a", Items: []TabItem{{Value: "a", Text: "A"}, {Value: "b", Text: "B"}}})
			tabs.Children[0].Widget.Flex.Width = Percent(100)
			for _, tab := range tabs.Children[0].Children {
				tab.Widget.Flex.Grow = 1
				if mode == "custom-control" {
					tab.Widget.PaintControl = func(*Renderer, *Widget, ControlState) bool { return true }
				}
			}
			if mode == "owned-skin" {
				ui.SetSkin(ownedSelectionSkin{})
			}
			if err := ui.AddTree(tabs); err != nil {
				t.Fatal(err)
			}
			layoutAt(t, ui, 400, 200)
			ui.StepEffects()
			ui.AnimationTime = 1
			ui.StepEffects()
			a, b := ui.byID["tabs::tab:a"], ui.byID["tabs::tab:b"]
			before := a.Bounds
			layoutAt(t, ui, 600, 200)
			if a.Bounds == before {
				t.Fatal("fixture did not resize the selected tab")
			}
			if indicator, ok := ui.SelectionIndicator(a.ID); !ok || indicator != a.Bounds {
				t.Fatalf("resize retained stale indicator: %+v, want %+v", indicator, a.Bounds)
			}
			for _, now := range []float64{1, 1.04, 1.08, 1.12, 1.16, 1.2} {
				ui.AnimationTime = now
				if ui.StepEffects() {
					t.Fatalf("settled resize requested another frame at %g", now)
				}
			}

			// A later selection still animates, including with a painter that
			// owns its highlight and reads the public indicator geometry.
			ui.AnimationTime = 2
			if err := ui.SetTabsValue("tabs", "b"); err != nil {
				t.Fatal(err)
			}
			ui.StepEffects()
			ui.AnimationTime = 2.08
			ui.StepEffects()
			indicator, ok := ui.SelectionIndicator(b.ID)
			if !ok || indicator.X <= a.Bounds.X || indicator.X >= b.Bounds.X {
				t.Fatalf("selection did not animate between tabs: %+v", indicator)
			}

			// Resizing during that selection also discards stale geometry.
			layoutAt(t, ui, 800, 200)
			if indicator, ok := ui.SelectionIndicator(b.ID); !ok || indicator != b.Bounds {
				t.Fatalf("resize retained an active selection tween: %+v, want %+v", indicator, b.Bounds)
			}
			ui.AnimationTime = 3
			ui.StepEffects() // The independent checked-state transition settles.
			ui.AnimationTime = 3.1
			if ui.StepEffects() {
				t.Fatal("selection continued repainting after settling")
			}
		})
	}
}
