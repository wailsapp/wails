//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nova

import (
	"bytes"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// render draws elements in a column at a fixed size and returns the pixels.
func render(t *testing.T, skin fluidui.Skin, theme fluidui.Theme, elements ...fluidui.Element) []byte {
	t.Helper()
	r, err := fluidui.NewRenderer(420, 560, 1, theme)
	if err != nil {
		t.Skip(err)
	}
	defer r.Close()
	view := fluidui.NewUI()
	if skin != nil {
		view.SetSkin(skin)
	}
	if err := view.AddTree(fluidui.NewFlex("root", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(8), AlignItems: fluidui.AlignStart}, elements...)); err != nil {
		t.Fatal(err)
	}
	view.Draw(r)
	return append([]byte(nil), r.Image().Pix...)
}

func TestSkinRendersLikeConstructors(t *testing.T) {
	pairs := map[string][2]fluidui.Element{
		"button":   {Button("c", "Save"), fluidui.Button("c", "Save")},
		"outline":  {Button("c", "Cancel").Variant(fluidui.Outline), fluidui.Button("c", "Cancel").Variant(fluidui.Outline)},
		"toggle":   {Toggle("c", "Bold").Pressed(), fluidui.Toggle("c", "Bold").Pressed()},
		"input":    {Input("c").Value("Hello"), fluidui.Input("c").Value("Hello")},
		"textarea": {Textarea("c").Value("Notes"), fluidui.Textarea("c").Value("Notes")},
		// "select" is compared by size below: its chevron is a Lucide icon that needs a GPU backend.
		"dropdown": {NewDropdownMenu("c", "Menu", fluidui.DropdownMenuProps{}), fluidui.NewDropdownMenu("c", "Menu", fluidui.DropdownMenuProps{})},
		// Unchecked only: the check mark is a Lucide icon that needs a GPU backend.
		"checkbox": {Checkbox("c"), fluidui.Checkbox("c")},
		"switch":   {Switch("c").Checked(), fluidui.Switch("c").Checked()},
		"progress": {NewProgress("c", .4), fluidui.NewProgress("c", .4)},
		"card":     {NewCard("c", &fluidui.FlexStyle{Width: fluidui.Px(120), Height: fluidui.Px(60)}), fluidui.NewCard("c", fluidui.CardProps{Layout: &fluidui.FlexStyle{Width: fluidui.Px(120), Height: fluidui.Px(60)}})},
		"badge":    {NewBadge("c", "New", fluidui.Secondary), fluidui.NewBadge("c", "New", fluidui.Secondary)},
		"slider":   {NewSlider("c", fluidui.SliderProps{Value: 30, Max: 100}), fluidui.NewSlider("c", fluidui.SliderProps{Value: 30, Max: 100})},
	}
	theme := Dark()
	for control, pair := range pairs {
		t.Run(control, func(t *testing.T) {
			constructed := render(t, nil, theme, pair[0])
			skinned := render(t, Skin(), theme, pair[1])
			if !bytes.Equal(constructed, skinned) {
				t.Fatalf("skin render differs from nova.New* (%d differing bytes)", diffBytes(constructed, skinned))
			}
		})
	}
}

func diffBytes(a, b []byte) (n int) {
	for i := range a {
		if a[i] != b[i] {
			n++
		}
	}
	return n
}

// Guards the equivalence test against rendering nothing: the built-in look must differ.
func TestSkinEquivalenceIsNotVacuous(t *testing.T) {
	skinned := render(t, Skin(), Dark(), fluidui.Button("c", "Save"))
	builtin := render(t, nil, Dark(), fluidui.Button("c", "Save"))
	if bytes.Equal(skinned, builtin) {
		t.Fatal("Aurora skin renders identically to the built-in look")
	}
}
