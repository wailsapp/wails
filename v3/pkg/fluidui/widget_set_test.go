package fluidui

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// TestTitledCardHasAHeaderOverItsContent: a card with a title gets a header holding the
// title, description and actions, with the content below it in the card's body.
func TestTitledCardHasAHeaderOverItsContent(t *testing.T) {
	view := testUI(t, idNewCard("card", CardProps{Title: "Orders", Description: "This week", Actions: []Element{idButton("export", "Export")}}, idText("body-text", "Rows")))
	for id, parent := range map[string]string{"card::header": "card", "card::title": "card::titles", "card::description": "card::titles", "export": "card::header", "body-text": "card::body"} {
		if w, ok := view.Lookup(id); !ok || w.Parent != parent {
			t.Errorf("%s: under %q, want %q", id, w.Parent, parent)
		}
	}
	header, _ := view.Bounds("card::header")
	body, _ := view.Bounds("card::body")
	if body.Y < header.Y+header.H {
		t.Fatalf("the content %v overlaps the header %v", body, header)
	}
	if plain := idNewCard("plain", CardProps{}); len(plain.Children) != 0 {
		t.Fatal("a card with no title grew a header")
	}
}

// partSkin records the parts it is asked for and paints them when claim is set.
type partSkin struct {
	DefaultSkin
	claim bool
	parts []PartPaint
}

func (s *partSkin) PaintPart(_ *Renderer, p *PartPaint) bool {
	s.parts = append(s.parts, *p)
	return s.claim
}

// TestRoundControlsOfferTheirBodyToTheSkin: a dial's cap is a PartControlBody the skin
// may paint with its own material, raised until it is pressed; without one, the dial
// fills and outlines the cap itself.
func TestRoundControlsOfferTheirBodyToTheSkin(t *testing.T) {
	for _, claim := range []bool{true, false} {
		gpu := &actionContentGPU{opacity: 1}
		r, err := NewGPURenderer(uihost.Key{}, 300, 100, 1, NeutralLight(), gpu)
		if err != nil {
			t.Fatal(err)
		}
		skin := &partSkin{claim: claim}
		r.skin = skin
		dial := idNewDial("dial", SliderProps{Value: 25, Max: 100})
		dial.Widget.Bounds = Rect{W: 52, H: 52}
		dial.Widget.Min, dial.Widget.Max, dial.Widget.Value = 0, 100, 25
		dial.Widget.PaintControl(r, dial.Widget, ControlState{State: State{Hovered: true}})
		r.Close()
		if len(skin.parts) != 1 || skin.parts[0].Kind != PartControlBody || !skin.parts[0].Raised || skin.parts[0].Fill.A == 0 {
			t.Fatalf("claim=%v: parts %+v", claim, skin.parts)
		}
		if body := skin.parts[0].Bounds; len(gpu.fills) > 0 && !claim {
			found := false
			for _, f := range gpu.fills {
				found = found || f.bounds == body
			}
			if !found {
				t.Fatalf("no fallback fill at the cap %v", body)
			}
		}
	}
}

// TestIconButtonsDrawOnlyTheirIcon: an icon button and an icon toggle draw the icon
// they were given, and neither their label nor the icon slots, which a skin would draw.
func TestIconButtonsDrawOnlyTheirIcon(t *testing.T) {
	for _, e := range []Element{
		idNewButton("add", "Add", ButtonProps{Icons: IconSlots{Leading: lucide.Plus}, IconOnly: true}),
		idNewToggle("grid", "Grid", ToggleProps{Icons: IconSlots{Leading: lucide.LayoutGrid}, IconOnly: true}),
	} {
		e.Widget.Bounds = Rect{W: 32, H: 32}
		gpu := paintActionContent(t, NeutralDark(), e, ControlState{})
		if len(gpu.icons) != 1 || gpu.icons[0].glyph == lucide.Save || len(gpu.labels) != 0 {
			t.Fatalf("%s: icons %+v labels %+v", e.Widget.ID, gpu.icons, gpu.labels)
		}
		if e.Widget.Tooltip == "" {
			t.Fatalf("%s has no tooltip naming it", e.Widget.ID)
		}
	}
}

// TestNotificationSeveritiesAreTones: each tone has its own colour and a name for the
// badge's tooltip, and the zero tone reads as information.
func TestNotificationSeveritiesAreTones(t *testing.T) {
	seen := map[string]bool{}
	for _, tone := range []Tone{ToneNone, ToneInfo, ToneSuccess, ToneWarning, ToneDestructive} {
		label, _ := severityInk(NeutralDark(), tone)
		seen[label] = true
	}
	if len(seen) != 4 || !seen["INFO"] || !seen["ERROR"] {
		t.Fatalf("labels: %v", seen)
	}
	if a, _ := severityInk(NeutralDark(), ToneNone); a != "INFO" {
		t.Fatalf("the zero tone is %s", a)
	}
}

// TestEveryPaintPathKnowsTheSkin: a widget's painter can ask the skin for a part however
// the UI is drawn, a partial repaint and a prepared draw included, not only by Draw.
func TestEveryPaintPathKnowsTheSkin(t *testing.T) {
	skin := &partSkin{}
	view := testUI(t, idNewDial("dial", SliderProps{Value: 25, Max: 100}))
	view.SetSkin(skin)
	gpu := &actionContentGPU{opacity: 1}
	r, err := NewGPURenderer(uihost.Key{}, 400, 700, 1, NeutralLight(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	view.DrawPrepared(r)
	if len(skin.parts) == 0 {
		t.Fatal("a prepared draw painted the dial without its skin")
	}
	if r.skin != Skin(skin) {
		t.Fatal("the renderer does not hold the UI's skin")
	}
}

// TestIconOnlyKeepsTheLabelAsTheName: an icon-only button's label is its tooltip and,
// as its text, its accessible name, though it is not drawn.
func TestIconOnlyKeepsTheLabelAsTheName(t *testing.T) {
	e := idNewButton("add", "Add", ButtonProps{Icons: IconSlots{Leading: lucide.Plus}, IconOnly: true})
	if e.Widget.Text != "Add" || e.Widget.Tooltip != "Add" || e.Widget.PaintControl == nil {
		t.Fatalf("icon-only button: text %q tooltip %q", e.Widget.Text, e.Widget.Tooltip)
	}
	if plain := idNewButton("save", "Save", ButtonProps{Icons: IconSlots{Leading: lucide.Save}}); plain.Widget.PaintControl != nil || plain.Widget.Tooltip != "" {
		t.Fatal("a button with an icon and a label became icon-only")
	}
}
