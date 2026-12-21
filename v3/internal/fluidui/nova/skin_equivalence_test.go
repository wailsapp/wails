package nova

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestSkinSizesSelectAndMenuLikeConstructors(t *testing.T) {
	r, err := testrender.New(400, 300, 1, Dark())
	if err != nil {
		t.Skip(err)
	}
	defer r.Close()
	layout := func(skin fluidui.Skin, a, b fluidui.Element) *fluidui.UI {
		view := fluidui.NewUI()
		if skin != nil {
			view.SetSkin(skin)
		}
		view.MeasureWidget = r.MeasureWidget
		if err := view.AddTree(fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, AlignItems: fluidui.AlignStart}, a, b).ID("root")); err != nil {
			t.Fatal(err)
		}
		if err := view.Layout(fluidui.Rect{W: 400, H: 300}); err != nil {
			t.Fatal(err)
		}
		return view
	}
	opts := []fluidui.SelectOption{{Value: "a", Label: "Alpha"}}
	built := layout(nil, Select("select").Options(opts), NewDropdownMenu("menu", "Menu", fluidui.DropdownMenuProps{Options: opts}))
	plain := layout(Skin(), fluidui.Select().ID("select").Options(opts), fluidui.NewDropdownMenu("Menu", fluidui.DropdownMenuProps{Options: opts}).ID("menu"))
	for _, id := range []string{"select", "menu"} {
		a, _ := built.Bounds(id)
		b, _ := plain.Bounds(id)
		if a.W != b.W || a.H != b.H {
			t.Errorf("%s: constructor %vx%v, skin %vx%v", id, a.W, a.H, b.W, b.H)
		}
	}
}
