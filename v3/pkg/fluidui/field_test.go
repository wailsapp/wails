package fluidui

import "testing"

func TestFieldLabelFocusErrorsAndHorizontalLayout(t *testing.T) {
	ui := NewUI()
	r, gpu := gpuRoutingRenderer(t, 480, 400, 1, NeutralDark())
	ui.MeasureWidget = r.MeasureWidget
	field := idField("email", idInput("email-input")).Label("Email").Required().Description("A real input").Error("Enter an address").Horizontal()
	if err := ui.AddTree(field); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 340, 300)
	clickElement(t, ui, "email::label")
	if ui.Focused() != "email-input" {
		t.Fatal("field label did not focus associated input")
	}
	if !ui.byID["email-input"].Invalid || ui.byID["email::error"].Hidden || ui.byID["email::label"].Text != "Email *" {
		t.Fatal("initial field validation/required state missing")
	}
	input, _ := ui.Bounds("email-input")
	description, _ := ui.Bounds("email::description")
	errorText, _ := ui.Bounds("email::error")
	if description.Y < input.Y+input.H || errorText.Y < description.Y+description.H || input.X+input.W > 340 {
		t.Fatalf("horizontal field placed help beside controls or overflowed: input %+v description %+v error %+v", input, description, errorText)
	}
	if err := ui.SetFieldError("email", ""); err != nil {
		t.Fatal(err)
	}
	if ui.byID["email-input"].Invalid || !ui.byID["email::error"].Hidden {
		t.Fatal("clearing field error left invalid treatment")
	}
	if err := ui.SetFieldError("email", "Try again"); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 340, 300)
	ui.Draw(r)
	assertOnlyGPUStorage(t, r)
	if gpu.texts < 3 || gpu.bitmaps != 0 {
		t.Fatal("field did not render native label/help/error text")
	}
}

func TestFieldCompositeValidationAndCheckableLabel(t *testing.T) {
	ui := NewUI()
	r, _ := gpuRoutingRenderer(t, 400, 400, 1, NeutralLight())
	ui.MeasureWidget = r.MeasureWidget
	group := idNewRadioGroup("choices", RadioGroupProps{Options: []Choice{{Value: "a", Text: "A"}, {Value: "b", Text: "B"}}})
	if err := ui.AddTree(idField("field", group).Label("Choice").Error("Choose one")); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 400, 300)
	if !ui.byID["choices::a"].Invalid || !ui.byID["choices::b"].Invalid {
		t.Fatal("initial validation did not reach composite controls")
	}
	clickElement(t, ui, "field::label")
	if !ui.byID["choices::a"].Checked || ui.Focused() != "choices::a" {
		t.Fatal("field label did not activate its associated radio")
	}
	if err := ui.SetFieldError("field", ""); err != nil {
		t.Fatal(err)
	}
	if ui.byID["choices::a"].Invalid || ui.byID["choices::b"].Invalid {
		t.Fatal("clearing composite validation failed")
	}
	if err := ui.Remove("choices"); err != nil {
		t.Fatal(err)
	}
	if err := ui.SetFieldError("field", "Missing"); err == nil {
		t.Fatal("accepted field with removed control")
	}
	if err := ui.AddTree(idFlexRow("pretend", idText("pretend::error", ""))); err != nil {
		t.Fatal(err)
	}
	if err := ui.SetFieldError("pretend", "Error"); err == nil {
		t.Fatal("accepted ordinary container as a field")
	}
}

func TestFieldKeepsCheckableIntrinsicWidthAndExplicitAlignment(t *testing.T) {
	for _, control := range []Element{idCheckbox("control"), idSwitch("control")} {
		ui := NewUI()
		r, _ := gpuRoutingRenderer(t, 1000, 240, 1, NeutralDark())
		ui.MeasureWidget = r.MeasureWidget
		if err := ui.AddTree(idField("field", control).Label("Enable")); err != nil {
			t.Fatal(err)
		}
		layoutAt(t, ui, 1000, 240)
		width, _ := r.MeasureWidget(control.Widget)
		if control.Widget.Bounds.W != width {
			t.Fatalf("%s stretched to %.0f, intrinsic %.0f", control.Widget.Kind, control.Widget.Bounds.W, width)
		}
	}
	ui := NewUI()
	r, _ := gpuRoutingRenderer(t, 400, 200, 1, NeutralLight())
	ui.MeasureWidget = r.MeasureWidget
	control := idCheckbox("custom").AlignSelf(AlignEnd)
	if err := ui.AddTree(idField("field", control).Label("Explicit alignment")); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 400, 200)
	if control.Widget.Flex.AlignSelf != AlignEnd {
		t.Fatal("field overwrote explicit control alignment")
	}
}

// A required field holds a line for its message, so that showing it moves nothing:
// the person's pointer is on the button below.
func TestRequiredFieldKeepsRoomForItsMessage(t *testing.T) {
	ui := NewUI()
	ui.MeasureWidget = func(w *Widget) (float64, float64) { return 200, 18 }
	tree := idFlexColumn("form", idField("title", idInput("title-input").WithBounds(Rect{H: 36})).Label("Title").Required(), idButton("save", "Save").Height(Px(36)))
	if err := ui.AddTree(tree); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 400, H: 400}); err != nil {
		t.Fatal(err)
	}
	before, _ := ui.Bounds("save")
	if err := ui.SetFieldError("title", "This field is required."); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 400, H: 400}); err != nil {
		t.Fatal(err)
	}
	after, _ := ui.Bounds("save")
	if after.Y != before.Y {
		t.Fatalf("the button moved from %v to %v", before.Y, after.Y)
	}
	message, _ := ui.Bounds("title::error")
	if message.H == 0 || message.Y+message.H > after.Y {
		t.Fatalf("message %+v, button %+v", message, after)
	}
}
