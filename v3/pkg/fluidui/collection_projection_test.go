package fluidui

import (
	"math"
	"testing"
)

type collectionProjectionCase struct {
	name      string
	transform Transform
	parent    *Transform
}

func collectionProjectionCases() []collectionProjectionCase {
	return []collectionProjectionCase{
		{"translation", Transform{X: 250, Y: 80}, nil},
		{"rotation", Transform{X: 230, Y: 120, Rotation: .45, OriginX: .5, OriginY: .5}, nil},
		{"perspective", Transform{X: 230, Y: 120, RotationY: .65, RotationX: -.2, Perspective: 500, OriginX: .5, OriginY: .5}, nil},
		{"nested", Transform{X: 40, Y: 30, RotationY: .5, Perspective: 600, OriginX: .5, OriginY: .5}, &Transform{X: 120, Y: 80, Rotation: -.2, ScaleX: .8, ScaleY: 1.1, OriginX: .5, OriginY: .5}},
	}
}

func configureCollectionProjection(t *testing.T, app *UI, root *Widget, c collectionProjectionCase) {
	t.Helper()
	root.Transform = &c.transform
	if c.parent != nil {
		parent := &Widget{ID: "projection-parent", Kind: CustomKind, Bounds: Rect{X: 100, Y: 60, W: 500, H: 350}, Transform: c.parent}
		addWidget(t, app, parent)
		root.Parent = parent.ID
	}
}

func collectionScreenPoint(app *UI, root *Widget, x, y float64) (float64, float64) {
	for w := root; w != nil; w = app.byID[w.Parent] {
		if w.Transform != nil {
			x, y = w.Transform.Point(app.worldBounds(w), x, y)
		}
	}
	return x, y
}

func clickCollection(app *UI, x, y float64) {
	app.PointerMove(x, y)
	app.PointerDown(x, y)
	app.PointerUp(x, y)
}

func TestProjectedVirtualListRowsAndWindowCallback(t *testing.T) {
	for _, c := range collectionProjectionCases() {
		t.Run(c.name, func(t *testing.T) {
			app, list, _ := listFixture(t, 50)
			configureCollectionProjection(t, app, list.root, c)
			row := list.RowBounds(2)
			x, y := collectionScreenPoint(app, list.root, row.X+50, row.Y+row.H/2)
			if got := list.RowAt(x, y); got != 2 {
				t.Fatalf("projected row = %d", got)
			}
			var pressX, pressY float64
			list.onPress = func(_ int, x, y float64) bool { pressX, pressY = x, y; return false }
			clickCollection(app, x, y)
			if list.Selected() != 2 || list.Hovered() != 2 {
				t.Fatal("projected row did not select/hover", list.Selected(), list.Hovered())
			}
			if pressX != x || pressY != y {
				t.Fatal("OnPress changed its window-coordinate contract")
			}
			ux, uy, ok := app.UnprojectPoint(list.root.ID, x, y)
			if !ok || math.Abs(ux-row.X-50) > 1e-7 || math.Abs(uy-row.Y-row.H/2) > 1e-7 {
				t.Fatal("unprojection", ux, uy, ok)
			}
			cover := &Widget{ID: "cover", Kind: ButtonKind, Bounds: Rect{x - 5, y - 5, 10, 10}}
			addWidget(t, app, cover)
			if list.RowAt(x, y) != -1 {
				t.Fatal("projected row ignored occlusion")
			}
			cover.Hidden = true
			if bar, _, visible := app.scrollBar(list.root, false); visible {
				bx, by := collectionScreenPoint(app, list.root, bar.X+bar.W/2, bar.Y+bar.H/2)
				if list.RowAt(bx, by) != -1 {
					t.Fatal("projected scrollbar selected a row")
				}
			}
			app.PointerMove(900, 700)
			if list.Hovered() != -1 {
				t.Fatal("leaving projected list kept hover")
			}
		})
	}
}

func TestProjectedVirtualGridCardsAndGaps(t *testing.T) {
	for _, c := range collectionProjectionCases() {
		t.Run(c.name, func(t *testing.T) {
			app, grid, _ := gridFixture(t, 30, VirtualGridOptions{})
			configureCollectionProjection(t, app, grid.root, c)
			box := grid.itemScreenBounds(4)
			x, y := collectionScreenPoint(app, grid.root, box.X+box.W/2, box.Y+box.H/2)
			if got := grid.IDAt(x, y); got != "item-0004" {
				t.Fatal("projected card", got)
			}
			clickCollection(app, x, y)
			if grid.Selected() != "item-0004" {
				t.Fatal("projected card click", grid.Selected())
			}
			x, y = collectionScreenPoint(app, grid.root, box.X+box.W+grid.gap/2, box.Y+box.H/2)
			if grid.IDAt(x, y) != "" {
				t.Fatal("projected gap selected card")
			}
		})
	}
}

func TestProjectedTreeDisclosureAndSelection(t *testing.T) {
	for _, c := range collectionProjectionCases() {
		t.Run(c.name, func(t *testing.T) {
			app, tree := treeFixture(t)
			configureCollectionProjection(t, app, tree.root, c)
			view := app.scrollViewport(tree.root)
			x, y := collectionScreenPoint(app, tree.root, view.X+10, view.Y+tree.rowHeight()/2)
			clickCollection(app, x, y)
			if !tree.expanded["src"] {
				t.Fatal("projected disclosure did not expand")
			}
			x, y = collectionScreenPoint(app, tree.root, view.X+80, view.Y+tree.rowHeight()*1.5)
			clickCollection(app, x, y)
			if tree.selected != "a" {
				t.Fatal("projected tree selected", tree.selected)
			}
		})
	}
}

func TestCollectionUnprojectionRejectsHiddenAndSingularSurfaces(t *testing.T) {
	app, list, _ := listFixture(t, 10)
	if _, _, ok := app.UnprojectPoint(list.root.ID, 900, 700); !ok {
		t.Fatal("outside point should remain mappable for captured input")
	}
	if _, _, ok := app.UnprojectPoint(list.root.ID, math.Inf(1), 20); ok {
		t.Fatal("non-finite point mapped")
	}
	if _, _, ok := app.UnprojectPoint("missing", 20, 20); ok {
		t.Fatal("missing widget mapped")
	}
	for _, transform := range []Transform{{RotationY: math.Pi, Perspective: 500, BackfaceHidden: true}, {RotationY: math.Pi / 2}} {
		list.root.Transform = &transform
		if _, _, ok := app.UnprojectPoint(list.root.ID, 20, 20); ok {
			t.Fatal("hidden/singular surface mapped")
		}
		if list.RowAt(20, 20) != -1 {
			t.Fatal("hidden/singular list accepted row")
		}
	}
}
