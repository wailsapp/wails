package transitioneditor

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"reflect"
	"testing"
)

func TestPropertiesEditSelectedRetainedElementAndReset(t *testing.T) {
	e, app, card, input := attachedFixture(t)
	e.SetTarget(card.Widget.ID)
	e.SetPropertiesVisible(true)
	original, _ := e.Properties(card.Widget.ID)
	for _, change := range [][2]string{{"width", "220px"}, {"padding-left", "12"}, {"padding-top", "8"}, {"margin-right", "16"}, {"gap", "14"}, {"background", "#123456"}, {"border", "#ABCDEF80"}, {"radius", "18"}, {"foreground", "#F0E0D0"}} {
		if err := e.SetProperty(change[0], change[1]); err != nil {
			t.Fatal(change, err)
		}
	}
	if card.Widget.Flex.Width != fluidui.Px(220) || card.Widget.Flex.Padding.Left != 12 || card.Widget.Flex.Margin.Right != 16 || card.Widget.Surface.Fill.Color != fluidui.RGB(0x123456) || card.Widget.Surface.Radius != 18 {
		t.Fatal("properties not applied", card.Widget)
	}
	if input.Widget.Text != "keep this draft" || input.Widget.Theme != nil || card.Widget.LayoutGroup.Duration != .24 {
		t.Fatal("properties changed state or transitions")
	}
	before, _ := e.Properties(card.Widget.ID)
	for _, change := range [][2]string{{"width", "NaN"}, {"height", "-2%"}, {"radius", "-1"}, {"padding-left", "Inf"}, {"background", "#oops"}, {"missing", ""}} {
		if err := e.SetProperty(change[0], change[1]); err == nil {
			t.Fatal("accepted invalid property", change)
		}
		after, _ := e.Properties(card.Widget.ID)
		if !reflect.DeepEqual(before, after) {
			t.Fatal("invalid edit changed element")
		}
	}
	snapshot, _ := e.Properties(card.Widget.ID)
	snapshot.Flex.Padding.Left = 999
	snapshot.Surface.Radius = 999
	if card.Widget.Flex.Padding.Left == 999 || card.Widget.Surface.Radius == 999 {
		t.Fatal("snapshot aliases live style")
	}
	e.resetProperties()
	reset, _ := e.Properties(card.Widget.ID)
	// Layout recomputes measured bounds; declarative properties restore exactly.
	reset.Bounds, original.Bounds = fluidui.Rect{}, fluidui.Rect{}
	if !reflect.DeepEqual(reset, original) {
		t.Fatalf("reset changed baseline: %+v %+v", reset, original)
	}
	if !app.Visible(e.id+"-properties") || app.Visible(e.id+"-motion-panel") {
		t.Fatal("properties page missing")
	}
}

func TestPropertyFieldsCommitValidationAndTargetSwitch(t *testing.T) {
	e, app, card, input := attachedFixture(t)
	e.SetTarget(card.Widget.ID)
	e.SetPropertiesVisible(true)
	if err := app.Layout(app.Viewport); err != nil {
		t.Fatal(err)
	}
	draft(t, app, e.id+"-property-width", "50%")
	app.KeyDown(fluidui.KeyEnter, false)
	if card.Widget.Flex.Width != fluidui.Percent(50) {
		t.Fatal("native input did not apply percentage width")
	}
	draft(t, app, e.id+"-property-radius", "invalid")
	app.KeyDown(fluidui.KeyEnter, false)
	if !e.fields["property-radius"].Invalid {
		t.Fatal("invalid field not marked")
	}
	e.SetTarget(input.Widget.ID)
	if e.fields["property-radius"].Invalid {
		t.Fatal("invalid draft leaked to new element")
	}
	if err := e.SetProperty("background", "#102030"); err != nil {
		t.Fatal(err)
	}
	if err := e.SetProperty("radius", "12"); err != nil {
		t.Fatal(err)
	}
	if input.Widget.Theme == nil || input.Widget.Theme.Card != fluidui.RGB(0x102030) || input.Widget.Theme.Corner(fluidui.RadiusMD) != 12 || e.fields["property-background"].Text != "#102030FF" {
		t.Fatal("native control override not reflected")
	}
	if input.Widget.Text != "keep this draft" {
		t.Fatal("style changed input text")
	}
	e.resetProperties()
	if input.Widget.Theme != nil {
		t.Fatal("reset kept local palette")
	}
}

func TestPropertyEditsRejectReplacedTargets(t *testing.T) {
	e, app, _, input := attachedFixture(t)
	e.SetTarget(input.Widget.ID)
	if err := app.Replace(input.Widget.ID, &fluidui.Widget{Kind: fluidui.ButtonKind, Text: "New"}); err != nil {
		t.Fatal(err)
	}
	if err := e.SetProperty("width", "200"); err == nil {
		t.Fatal("edited replacement using stale inspector")
	}
	if err := e.Refresh(); err != nil {
		t.Fatal(err)
	}
	if err := e.SetProperty("width", "200"); err != nil {
		t.Fatal(err)
	}
	w, _ := app.Lookup(input.Widget.ID)
	if w.Flex == nil || w.Flex.Width != fluidui.Px(200) || w.Bounds.W != 200 {
		t.Fatal("initially implicit flex item ignored width", w.Bounds)
	}
}

func TestInspectorPreservesTextScaledLengths(t *testing.T) {
	for _, length := range []fluidui.Length{fluidui.Px(24), fluidui.Percent(40), fluidui.TextPx(36), {}} {
		actual, err := parsePropertyLength(propertyLength(length))
		if err != nil || actual != length {
			t.Fatal(length, actual, err)
		}
	}
	e, _, card, _ := attachedFixture(t)
	e.SetTarget(card.Widget.ID)
	if err := e.SetProperty("height", "48textpx"); err != nil {
		t.Fatal(err)
	}
	if card.Widget.Flex.Height != fluidui.TextPx(48) {
		t.Fatal("text scaling unit lost")
	}
}
