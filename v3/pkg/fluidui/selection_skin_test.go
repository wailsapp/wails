package fluidui

import "testing"

type ownedSelectionSkin struct{ DefaultSkin }

func (ownedSelectionSkin) OwnsSelectionIndicator(kind Kind) bool { return kind == TabKind }

func TestSelectionHighlightOwnershipPreservesBuiltInAndCustomPaint(t *testing.T) {
	for _, mode := range []string{"builtin", "default-skin", "owned-skin", "custom-control"} {
		t.Run(mode, func(t *testing.T) {
			ui := NewUI()
			ui.Motion = DefaultMotion()
			root := idNewTabs("tabs", TabsProps{Value: "a", Items: []TabItem{{Value: "a", Text: "A"}, {Value: "b", Text: "B"}}})
			if err := ui.AddTree(root); err != nil {
				t.Fatal(err)
			}
			group := idNewToggleGroup("group", ToggleGroupProps{Values: []string{"a"}, Options: []Choice{{Value: "a", Text: "A"}, {Value: "b", Text: "B"}}})
			if err := ui.AddTree(group); err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "default-skin":
				ui.SetSkin(DefaultSkin{})
			case "owned-skin":
				ui.SetSkin(ownedSelectionSkin{})
			case "custom-control":
				for _, id := range []string{"tabs::tab:a", "tabs::tab:b", "group::a", "group::b"} {
					ui.byID[id].PaintControl = func(*Renderer, *Widget, ControlState) bool { return true }
				}
			}
			layoutAt(t, ui, 400, 200)
			ui.StepEffects()
			r, gpu := gpuRoutingRenderer(t, 400, 200, 1, NeutralLight())
			for _, id := range []string{"tabs::tab:a", "group::a"} {
				selected := ui.byID[id]
				if _, ok := ui.SelectionIndicator(selected.ID); !ok {
					t.Fatal("custom visual ownership lost native selection geometry")
				}
				gpu.fills = 0
				ui.drawSelections(r, selected.Parent)
				wantDefault := mode != "custom-control" && (mode != "owned-skin" || selected.Kind != TabKind)
				if (gpu.fills > 0) != wantDefault {
					t.Fatalf("%s: built-in indicator painted=%v, want=%v", selected.Kind, gpu.fills > 0, wantDefault)
				}
			}
		})
	}
}
