package fluidui

import (
	"image/color"
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

type tagPartSkin struct {
	DefaultSkin
	claim bool
	parts []PartPaint
}

func (s *tagPartSkin) PaintPart(r *Renderer, part *PartPaint) bool {
	if part.Kind != PartTagChip {
		return false
	}
	s.parts = append(s.parts, *part)
	if !s.claim {
		return false
	}
	r.Fill(part.Bounds, 2, r.Theme.Secondary)
	part.Ink = RGB(0x13579b)
	return true
}

type tagPaintCall struct {
	bounds Rect
	text   string
	icon   lucide.Icon
	ink    color.NRGBA
	radius float64
}
type tagPartGPU struct {
	recordingGPU
	calls []tagPaintCall
}

func (g *tagPartGPU) Fill(b Rect, radius float64, ink color.Color) {
	g.calls = append(g.calls, tagPaintCall{bounds: b, radius: radius, ink: color.NRGBAModel.Convert(ink).(color.NRGBA)})
}
func (g *tagPartGPU) Text(b Rect, text string, _ float64, _ int, ink color.Color, _ bool, _ float64) {
	g.calls = append(g.calls, tagPaintCall{bounds: b, text: text, ink: color.NRGBAModel.Convert(ink).(color.NRGBA)})
}
func (g *tagPartGPU) DrawIcon(b Rect, icon lucide.Icon, _ float64, ink color.NRGBA) {
	g.calls = append(g.calls, tagPaintCall{bounds: b, icon: icon, ink: ink})
}

func drawTagSkin(t *testing.T, skin Skin) (*UI, *TagInput, *tagPartGPU) {
	t.Helper()
	app := NewUI()
	app.SetSkin(skin)
	tags, err := app.AddTagInput(TagInputOptions{ID: "tags", Tags: []string{"gpu"}, Flex: &FlexStyle{Width: Px(280)}})
	if err != nil {
		t.Fatal(err)
	}
	gpu := &tagPartGPU{recordingGPU: recordingGPU{opacity: 1}}
	r, err := newGPURenderer(320, 120, 1, NeutralLight(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	app.Draw(r)
	return app, tags, gpu
}

func TestTagChipSkinKeepsContentAndRemoval(t *testing.T) {
	skin := &tagPartSkin{claim: true}
	app, tags, gpu := drawTagSkin(t, skin)
	label, icon := false, false
	for _, call := range gpu.calls {
		if call.text == "gpu" || call.icon == lucide.X {
			if call.ink != RGB(0x13579b) {
				t.Fatalf("skin ink was not used for tag content: %+v", call)
			}
			label = label || call.text == "gpu"
			icon = icon || call.icon == lucide.X
		}
	}
	if !label || !icon || len(skin.parts) != 1 || skin.parts[0].Label != "gpu" {
		t.Fatal("skin lost the label, remove icon or composite part")
	}
	b, _ := app.Bounds("tags::chip:0")
	app.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	app.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	if len(tags.Tags()) != 0 {
		t.Fatal("skinned chip lost its removal action")
	}
}

func TestDeclinedTagChipSkinPreservesBuiltInPaint(t *testing.T) {
	_, _, builtin := drawTagSkin(t, nil)
	skin := &tagPartSkin{}
	_, _, declined := drawTagSkin(t, skin)
	if len(skin.parts) != 1 || !reflect.DeepEqual(builtin.calls, declined.calls) {
		t.Fatal("declining the chip part changed built-in content or geometry")
	}
}
