package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"os"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestProjectedCollectionsNativeSelection(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t-%gx", dark, scale), func(t *testing.T) {
				b, err := gpudraw.New(int(1000*scale), int(600*scale), scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				theme := borealis.Light()
				if dark {
					theme = borealis.Dark()
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, int(1000*scale), int(600*scale), scale, theme, b)
				if err != nil {
					b.Close()
					t.Fatal(err)
				}
				defer r.Close()
				app := fluidui.NewUI()
				app.SetSkin(borealis.Skin())
				app.MeasureWidget = r.MeasureWidget
				slot := func(id string) fluidui.Element {
					return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0)}).ID(id)
				}
				stage := fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Px(900), Height: fluidui.Px(450), Padding: fluidui.AllEdges(20), Gap: 16}, slot("list-slot"), slot("tree-slot"), slot("grid-slot")).ID("stage")
				if err := app.AddTree(stage); err != nil {
					t.Fatal(err)
				}
				grow := fluidui.FlexStyle{Grow: 1, Width: fluidui.Percent(100), MinHeight: fluidui.Px(0)}
				list, err := app.AddVirtualList(fluidui.VirtualListOptions{ID: "list", Parent: "list-slot", Flex: &grow, Count: 40, RowHeight: 24, Paint: func(r *fluidui.Renderer, index int, box fluidui.Rect, state fluidui.VirtualRowState) {
					if state.Selected {
						r.Fill(box, 0, r.Theme.Accent)
					}
					r.Text(box, fmt.Sprintf("Row %d", index), 13, 400, r.Theme.Foreground, false)
				}})
				if err != nil {
					t.Fatal(err)
				}
				tree, err := app.AddTreeView(fluidui.TreeViewOptions{ID: "tree", Parent: "tree-slot", Flex: &grow, Nodes: []fluidui.TreeNode{{ID: "parent", Text: "Folder"}, {ID: "child", Parent: "parent", Text: "Child"}, {ID: "other", Text: "Other"}}})
				if err != nil {
					t.Fatal(err)
				}
				items := make([]fluidui.GridItem, 12)
				for i := range items {
					items[i] = fluidui.GridItem{ID: fmt.Sprint(i)}
				}
				grid, err := app.AddVirtualGrid(fluidui.VirtualGridOptions{ID: "grid", Parent: "grid-slot", Flex: &grow, MinItemWidth: 100, ItemHeight: 58, Gap: 10, Items: items, Paint: func(r *fluidui.Renderer, item fluidui.GridItem, _ int, box fluidui.Rect, state fluidui.GridItemState) {
					fill := r.Theme.Card
					if state.Selected {
						fill = r.Theme.Accent
					}
					r.Fill(box, 6, fill)
					r.Text(box, "Card "+item.ID, 13, 400, r.Theme.Foreground, true)
				}})
				if err != nil {
					t.Fatal(err)
				}
				view := fluidui.Rect{W: 1000, H: 600}
				if err := app.Layout(view); err != nil {
					t.Fatal(err)
				}
				stageBounds, _ := app.Bounds(stage.Widget.ID)
				listBounds, _ := app.Bounds(list.Root().ID)
				gridBounds, _ := app.Bounds(grid.Root().ID)
				treeBounds, _ := app.Bounds(tree.Root().ID)
				stageTransform := fluidui.Transform{X: 40, Y: 60, RotationY: .35, RotationX: -.12, Perspective: 1200, OriginX: .5, OriginY: .5}
				listTransform := fluidui.Transform{Rotation: -.05, OriginX: .5, OriginY: .5}
				gridTransform := fluidui.Transform{Rotation: .05, OriginX: .5, OriginY: .5}
				stage.Widget.Transform = &stageTransform
				list.Root().Transform = &listTransform
				grid.Root().Transform = &gridTransform
				click := func(root *fluidui.Widget, box fluidui.Rect, x, y float64) {
					if root.Transform != nil {
						x, y = root.Transform.Point(box, x, y)
					}
					x, y = stageTransform.Point(stageBounds, x, y)
					app.PointerMove(x, y)
					app.PointerDown(x, y)
					app.PointerUp(x, y)
				}
				for frame := range 12 {
					app.Update(time.Duration(frame) * time.Second / 60)
					if err := app.Layout(view); err != nil {
						t.Fatal(err)
					}
					switch frame {
					case 1:
						row := list.RowBounds(2)
						click(list.Root(), listBounds, row.X+40, row.Y+row.H/2)
						if list.Selected() != 2 {
							t.Fatal("projected list click", list.Selected())
						}
					case 3:
						card := grid.ItemBounds("2")
						click(grid.Root(), gridBounds, card.X+card.W/2, card.Y+card.H/2)
						if grid.Selected() != "2" {
							t.Fatal("projected grid click", grid.Selected())
						}
					case 5:
						click(tree.Root(), treeBounds, treeBounds.X+10, treeBounds.Y+15)
						if len(tree.State().Expanded) != 1 {
							t.Fatal("projected disclosure", tree.State())
						}
					case 7:
						click(tree.Root(), treeBounds, treeBounds.X+80, treeBounds.Y+45)
						if tree.State().Selected != "child" {
							t.Fatal("projected tree click", tree.State())
						}
					}
					b.BeginFrame()
					r.Clear()
					app.DrawPrepared(r)
					b.EndFrame()
					if x, y, n, _ := b.VerifyFrame(); n != 0 {
						t.Fatalf("frame%d differs%dbytes at%d,%d", frame, n, x, y)
					}
					if frame == 9 {
						saveEffectFrame(t, b, fmt.Sprintf("collections-projected-%t-%gx.png", dark, scale))
					}
				}
			})
		}
	}
}
