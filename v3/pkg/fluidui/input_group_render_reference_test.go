//go:build reference && (linux || darwin || windows)

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package fluidui

import (
	"fmt"
	"image"
	"math"
	"strings"
	"testing"
)

func TestInputGroupButtonIconAndTextUseOneLayout(t *testing.T) {
	opacityBackends(t, func(t *testing.T, r *Renderer) {
		for _, size := range []InputGroupButtonSize{InputGroupButtonXS, InputGroupButtonSM, InputGroupButtonIconXS, InputGroupButtonIconSM} {
			w := &Widget{ID: "button", Kind: InputGroupButtonKind, Text: "Go", Icon: "plus", InputGroupButton: &InputGroupButtonOptions{Size: size}, Variant: Secondary}
			width, height := r.inputGroupPartSize(w)
			textWidth, _ := r.Measure("Go", 14, 500)
			wantWidth, wantHeight := textWidth+34, 24.
			if size == InputGroupButtonSM {
				wantWidth, wantHeight = textWidth+42, 32
			} else if size == InputGroupButtonIconXS {
				wantWidth = 24
			} else if size == InputGroupButtonIconSM {
				wantWidth, wantHeight = 32, 32
			}
			if width != wantWidth || height != wantHeight {
				t.Fatalf("%s icon/text natural size=%gx%g, want %gx%g", size, width, height, wantWidth, wantHeight)
			}
		}
		ui := NewUI()
		button := &Widget{ID: "action", Kind: InputGroupButtonKind, Text: "Go", Icon: "plus", Variant: Secondary, Bounds: Rect{20, 20, 80, 24}}
		addWidget(t, ui, button)
		ui.Draw(r)
		withIcon := r.Image()
		button.Icon = ""
		r.Clear()
		ui.Draw(r)
		plain := r.Image()
		changed := false
		for y := 25; y < 40; y++ {
			for x := 35; x < 47; x++ {
				changed = changed || withIcon.RGBAAt(x, y) != plain.RGBAAt(x, y)
			}
		}
		if !changed {
			t.Fatal("button dropped icon when text was also provided")
		}
	})
}

func TestInputGroupRenderedCaretAndResizeGeometry(t *testing.T) {
	for _, backend := range []string{"cairo"} {
		for _, dark := range []bool{false, true} {
			for _, scale := range []float64{1, 2} {
				t.Run(fmt.Sprintf("%s/dark=%t/%gx", backend, dark, scale), func(t *testing.T) {
					theme := NeutralLight()
					if dark {
						theme = NeutralDark()
					}
					ui := NewUI()
					for _, w := range []*Widget{
						{ID: "group", Kind: InputGroupKind, Bounds: Rect{X: 20, Y: 20}},
						{ID: "input", Parent: "group", Kind: InputKind, Text: "WiiiW moving text"},
						{ID: "prefix", Parent: "group", Kind: InputGroupAddonKind},
						{ID: "prefix-text", Parent: "prefix", Kind: InputGroupTextKind, Text: "Find"},
						{ID: "area-group", Kind: InputGroupKind, Bounds: Rect{X: 20, Y: 90, H: 180}},
						{ID: "area", Parent: "area-group", Kind: TextareaKind, Text: strings.Repeat("Several wider words wrap within the grouped textarea.\n", 5)},
						{ID: "footer", Parent: "area-group", Kind: InputGroupAddonKind, InputGroupAddon: &InputGroupAddonOptions{Align: InputGroupBlockEnd}},
						{ID: "send", Parent: "footer", Kind: InputGroupButtonKind, Text: "Send"},
					} {
						addWidget(t, ui, w)
					}
					ui.SetSelection("area", 18, 6)
					var wideRows int
					for step, width := range []int{900, 420, 900} {
						r := cairoResponsiveTextRenderer(t, width, scale, theme)
						ui.MeasureWidget = r.MeasureWidget
						ui.byID["group"].Flex = &FlexStyle{Width: Px(float64(width) - 40)}
						ui.byID["area-group"].Flex = &FlexStyle{Width: Px(float64(width)/2 - 30)}
						ui.setFocus(ui.byID["input"], false)
						ui.SetSelection("input", 2, 2)
						ui.Draw(r)
						input, area := ui.byID["input"], ui.byID["area"]
						b, _ := ui.Bounds("input")
						p := input.textPresentation
						size, lineHeight := 14., 20.
						if width < 768 {
							size, lineHeight = 16, 24
						}
						if p.fontSize != size || p.lineHeight != lineHeight || p.insets.Left != 8 || !p.borderless {
							t.Fatalf("resize %d stale typography/insets: %+v", width, p)
						}
						prefix, _ := r.Measure("Wi", size, 400)
						x := b.X + 8 + prefix
						if got := ui.textCaretAt(input, x, b.Y+18); got != 2 {
							t.Fatalf("resize %d input hit caret=%d, want 2", width, got)
						}
						focused := r.Image()
						ui.focused = ""
						r.Clear()
						ui.Draw(r)
						plain := r.Image()
						changed := image.Rectangle{}
						for py := int((b.Y + 5) * scale); py < int((b.Y+b.H-5)*scale); py++ {
							for px := int((b.X + 5) * scale); px < int((b.X+b.W-5)*scale); px++ {
								a, b := focused.RGBAAt(px, py), plain.RGBAAt(px, py)
								// The browser's focused opaque border changes dark
								// background compositing by one byte. Ignore that,
								// retaining the high-contrast caret coverage.
								if math.Abs(float64(a.R)-float64(b.R)) > 10 || math.Abs(float64(a.G)-float64(b.G)) > 10 || math.Abs(float64(a.B)-float64(b.B)) > 10 {
									changed = changed.Union(image.Rect(px, py, px+1, py+1))
								}
							}
						}
						// Borderless browser inputs keep their normal half-pixel text
						// baseline correction. Only the caret should change in this crop.
						y := b.Y + .5 + (b.H-size-2)/2
						want := image.Rect(int(math.Floor(x*scale)), int(math.Floor(y*scale)), int(math.Ceil((x+1)*scale)), int(math.Ceil((y+size+2)*scale)))
						if changed.Empty() || math.Abs(float64(changed.Min.X-want.Min.X)) > 1 || math.Abs(float64(changed.Max.X-want.Max.X)) > 1 || math.Abs(float64(changed.Min.Y-want.Min.Y)) > 1 || math.Abs(float64(changed.Max.Y-want.Max.Y)) > 1 {
							t.Fatalf("resize %d caret pixels=%v, want %v", width, changed, want)
						}
						ap := area.textPresentation
						if a, c, _ := ui.Selection("area"); a != 18 || c != 6 {
							t.Fatal("resize changed textarea selection")
						}
						if step == 0 {
							wideRows = len(ap.rows)
						} else if step == 1 && len(ap.rows) <= wideRows || step == 2 && len(ap.rows) != wideRows {
							t.Fatalf("textarea did not reflow and restore: rows=%d wide=%d", len(ap.rows), wideRows)
						}
						ab, _ := ui.Bounds("area")
						row := ap.rows[1]
						caret := row.start + 2
						if got := ui.textCaretAt(area, ab.X+12+row.x(caret), ab.Y+12+1.5*lineHeight); got != caret {
							t.Fatalf("resize %d textarea hit=%d, want %d", width, got, caret)
						}
						r.Close()
					}
				})
			}
		}
	}
}
