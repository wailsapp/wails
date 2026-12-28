//go:build reference && (linux || darwin || windows)

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package fluidui

import (
	"image/color"
	"testing"
)

func TestSheetRendersOnlyItsInwardBorderAndDimsBackground(t *testing.T) {
	for _, side := range []SheetSide{SheetLeft, SheetRight, SheetTop, SheetBottom} {
		t.Run(string(side), func(t *testing.T) {
			opacityBackends(t, func(t *testing.T, r *Renderer) {
				ui := NewUI()
				sheet := &Widget{ID: "sheet", Kind: SheetKind, Open: true, HideClose: true, Sheet: &SheetOptions{Side: side, Extent: 50}}
				addWidget(t, ui, sheet)
				ui.Draw(r)
				var border, interior, outside [2]int
				switch side {
				case SheetLeft:
					border, interior, outside = [2]int{49, 64}, [2]int{20, 64}, [2]int{170, 64}
				case SheetRight:
					border, interior, outside = [2]int{174, 64}, [2]int{200, 64}, [2]int{50, 64}
				case SheetTop:
					border, interior, outside = [2]int{112, 49}, [2]int{112, 20}, [2]int{112, 120}
				case SheetBottom:
					border, interior, outside = [2]int{112, 78}, [2]int{112, 100}, [2]int{112, 5}
				}
				wantOpacityPixel(t, r, border[0], border[1], color.RGBA{r.Theme.Border.R, r.Theme.Border.G, r.Theme.Border.B, 255})
				wantOpacityPixel(t, r, interior[0], interior[1], color.RGBA{255, 255, 255, 255})
				wantOpacityPixel(t, r, outside[0], outside[1], color.RGBA{127, 127, 127, 255})
			})
		})
	}
}
