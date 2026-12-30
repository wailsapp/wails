//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package borealis

import (
	"bytes"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestBorealisMotionRetainsFallbackToggleGroupSelection(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		paint := func(values []string) []byte {
			r, err := fluidui.NewRenderer(300, 80, 1, theme)
			if err != nil {
				t.Skip(err)
			}
			defer r.Close()
			view := fluidui.NewUI()
			view.SetSkin(Skin())
			view.Motion = Skin().Motion()
			group := fluidui.NewToggleGroup("alignment", fluidui.ToggleGroupProps{
				Options: []fluidui.Choice{{Value: "left", Text: "Left"}, {Value: "right", Text: "Right"}}, Values: values,
			})
			if err := view.AddTree(group); err != nil {
				t.Fatal(err)
			}
			view.Draw(r)
			return append([]byte(nil), r.Image().Pix...)
		}
		empty, left, right := paint(nil), paint([]string{"left"}), paint([]string{"right"})
		if bytes.Equal(left, empty) || bytes.Equal(right, empty) || bytes.Equal(left, right) {
			t.Fatalf("dark=%v: the global skin suppressed a fallback toggle group's selected highlight", theme.Dark)
		}
	}
}
