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

func TestSystemPreferencesNativeScaledControls(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	backend, err := gpudraw.New(760, 600, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 760, 600, 1, borealis.Light(), backend)
	if err != nil {
		t.Fatal(err)
	}
	defer renderer.Close()
	model := fluidui.NewUI()
	model.SetSkin(borealis.Skin())
	input := fluidui.NewInput(fluidui.InputProps{Value: "Retained native text"}).ID("name")
	choose := fluidui.NewSelect(fluidui.SelectProps{Options: []fluidui.SelectOption{{Value: "a", Label: "First option"}, {Value: "b", Label: "Second option"}}}).ID("select")
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(24), Gap: 16},
		fluidui.NewTypography("System preferences", fluidui.TypographyProps{Style: fluidui.Heading2}).ID("title"), input, choose,
		fluidui.NewButton("Save changes", fluidui.ButtonProps{}).ID("save")).ID("controls")
	if err := model.AddTree(root); err != nil {
		t.Fatal(err)
	}
	model.MeasureWidget, model.MeasureTextBaseline = renderer.MeasureWidget, renderer.MeasureTextBaseline
	game := &Stage{UI: model, Renderer: renderer, Width: 760, Height: 600}
	binding := FollowSystemPreferences(borealis.Light(), borealis.Dark(), fluidui.PreferenceAll)
	for index, state := range []struct {
		scale          float64
		dark, contrast bool
		locale         string
	}{{1, false, false, "en-AU"}, {1.5, true, false, "fr-FR"}, {2, false, true, "de-DE"}} {
		preferences := fluidui.SystemPreferences{Known: fluidui.PreferenceColorScheme | fluidui.PreferenceHighContrast | fluidui.PreferenceTextScale | fluidui.PreferenceReducedMotion | fluidui.PreferenceLocale, Dark: state.dark, HighContrast: state.contrast, ReducedMotion: true, TextScale: state.scale, Locale: state.locale}
		if err := binding.Apply(game, preferences); err != nil {
			t.Fatal(err)
		}
		if err := model.Layout(fluidui.Rect{W: 760, H: 600}); err != nil {
			t.Fatal(err)
		}
		if err := model.OpenSelect("select"); err != nil {
			t.Fatal(err)
		}
		for frame := 0; frame < 3; frame++ {
			backend.BeginFrame()
			renderer.Clear()
			model.DrawPrepared(renderer)
			backend.EndFrame()
			if x, y, n, _ := backend.VerifyFrame(); n != 0 {
				t.Fatalf("state%d retained pixels mismatch at%d,%d: %d", index, x, y, n)
			}
		}
		saveEffectFrame(t, backend, fmt.Sprintf("preferences-%d.png", index))
		snapshot := model.AccessibilityTree()
		clicked := false
		for _, node := range snapshot {
			if node.Name == "Second option" && node.Role == fluidui.AccessibilityMenuItem {
				box := node.VisibleBounds
				model.PointerDown(box.X+box.W/2, box.Y+box.H/2)
				model.PointerUp(box.X+box.W/2, box.Y+box.H/2)
				clicked = true
				break
			}
		}
		if !clicked || choose.Widget.Choice != "b" || input.Widget.Text != "Retained native text" {
			t.Fatal("scaled menu click or retained input failed")
		}
	}
}

func TestSystemPreferencesNativeCollections(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	backend, err := gpudraw.New(900, 520, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 900, 520, 1, borealis.Light(), backend)
	if err != nil {
		t.Fatal(err)
	}
	defer renderer.Close()
	model := fluidui.NewUI()
	model.SetSkin(borealis.Skin())
	slot := func(id string) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1, MinWidth: fluidui.Px(0), Basis: fluidui.Px(0)}).ID(id)
	}
	if err := model.AddTree(fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(16), Gap: 16}, slot("list-slot"), slot("tree-slot"), slot("grid-slot")).ID("page")); err != nil {
		t.Fatal(err)
	}
	grow := fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0), Width: fluidui.Percent(100)}
	list, err := model.AddVirtualList(fluidui.VirtualListOptions{ID: "list", Parent: "list-slot", Flex: &grow, Count: 100, Paint: func(r *fluidui.Renderer, index int, b fluidui.Rect, state fluidui.VirtualRowState) {
		r.Text(b, fmt.Sprintf("List row %d", index), 13, 400, r.Theme.Foreground, false)
	}})
	if err != nil {
		t.Fatal(err)
	}
	nodes := make([]fluidui.TreeNode, 100)
	rows := make([]fluidui.DataGridRow, 100)
	for i := range nodes {
		nodes[i] = fluidui.TreeNode{ID: fmt.Sprint(i), Text: fmt.Sprintf("Tree row %d", i)}
		rows[i] = fluidui.DataGridRow{ID: fmt.Sprint(i), Cells: []string{fmt.Sprintf("Record %d", i), fmt.Sprint(i)}}
	}
	if _, err := model.AddTreeView(fluidui.TreeViewOptions{ID: "tree", Parent: "tree-slot", Flex: &grow, Nodes: nodes}); err != nil {
		t.Fatal(err)
	}
	if _, err := model.AddDataGrid(fluidui.DataGridOptions{ID: "grid", Parent: "grid-slot", Flex: &grow, Columns: []fluidui.DataGridColumn{{ID: "name", Title: "Name", Width: 100}, {ID: "value", Title: "Value", Width: 60}}, Rows: rows}); err != nil {
		t.Fatal(err)
	}
	model.MeasureWidget, model.MeasureTextBaseline = renderer.MeasureWidget, renderer.MeasureTextBaseline
	game := &Stage{UI: model, Renderer: renderer, Width: 900, Height: 520}
	binding := FollowSystemPreferences(borealis.Light(), borealis.Dark(), fluidui.PreferenceAll)
	for index, scale := range []float64{1, 1.5, 2} {
		p := fluidui.SystemPreferences{Known: fluidui.PreferenceTextScale | fluidui.PreferenceColorScheme | fluidui.PreferenceReducedMotion, TextScale: scale, Dark: index == 1, ReducedMotion: true}
		if err := binding.Apply(game, p); err != nil {
			t.Fatal(err)
		}
		if err := model.Layout(fluidui.Rect{W: 900, H: 520}); err != nil {
			t.Fatal(err)
		}
		for frame := 0; frame < 3; frame++ {
			backend.BeginFrame()
			renderer.Clear()
			model.DrawPrepared(renderer)
			backend.EndFrame()
			if x, y, n, _ := backend.VerifyFrame(); n != 0 {
				t.Fatalf("state%d differs at%d,%d:%d", index, x, y, n)
			}
		}
		row := list.RowBounds(2)
		model.PointerDown(row.X+10, row.Y+row.H/2)
		model.PointerUp(row.X+10, row.Y+row.H/2)
		if list.Selected() != 2 || row.H != 22*scale {
			t.Fatal("scaled collection click geometry failed", row, list.Selected())
		}
		saveEffectFrame(t, backend, fmt.Sprintf("preference-collections-%d.png", index))
	}
}
