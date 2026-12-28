package fluidui

import (
	"strings"
	"testing"
	"time"
)

func TestRemovePreservesUnrelatedPointerCapture(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	clicks := 0
	if err := ui.AddTree(idButton("press", "Press").OnClick(func() { clicks++ }).WithBounds(Rect{20, 20, 100, 36}), idText("remove", "Remove me")); err != nil {
		t.Fatal(err)
	}
	ui.PointerDown(30, 30)
	if err := ui.Remove("remove"); err != nil {
		t.Fatal(err)
	}
	ui.PointerUp(30, 30)
	if clicks != 1 {
		t.Fatal("removing unrelated widget cancelled a valid click")
	}
}

func TestRemoveOverlayRestoresFocusAndPermitsIDReuse(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	closed, blurred := 0, 0
	input := idInput("dialog-input").WithBounds(Rect{20, 50, 180, 36})
	input.Widget.OnEvent = func(e Event) {
		if e.Type == Blur {
			blurred++
		}
	}
	dialog := idDialog("dialog", input).Title("Dialog").OnOpenChange(func(open bool) {
		if !open {
			closed++
			if err := ui.AddTree(idButton("dialog", "Replacement")); err != nil {
				t.Error(err)
			}
		}
	}).WithBounds(Rect{100, 100, 300, 200})
	if err := ui.AddTree(idButton("open", "Open").Trigger("dialog"), dialog); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus("open"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	if err := ui.Focus("dialog-input"); err != nil {
		t.Fatal(err)
	}
	if err := ui.Remove("dialog"); err != nil {
		t.Fatal(err)
	}
	if ui.Focused() != "open" || len(ui.overlays) != 0 || closed != 1 || blurred != 1 {
		t.Fatalf("removal lifecycle focus=%q overlays=%v close=%d blur=%d", ui.Focused(), ui.overlays, closed, blurred)
	}
	if ui.byID["dialog"].Kind != ButtonKind || ui.byID["dialog::close"] != nil || ui.byID["dialog-input"] != nil {
		t.Fatal("generated children survived or replacement was removed")
	}
}

func TestRemoveGeneratedDatePickerAndLiveMenu(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	if err := ui.AddTree(idNewDatePicker("date", DatePickerProps{})); err != nil {
		t.Fatal(err)
	}
	if err := ui.Remove("date"); err != nil {
		t.Fatal(err)
	}
	for id := range ui.byID {
		if strings.HasPrefix(id, "date") {
			t.Fatalf("generated widget survived: %s", id)
		}
	}
	closed := 0
	w := &Widget{ID: "menu", Kind: DropdownKind, Options: []SelectOption{{Value: "item", Label: "Item"}}, OnEvent: func(e Event) {
		if e.Type == OpenChange && e.Value == false {
			closed++
		}
	}}
	if err := ui.Add(w); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenMenu("menu"); err != nil {
		t.Fatal(err)
	}
	if err := ui.Remove("menu"); err != nil {
		t.Fatal(err)
	}
	if ui.selectMenu != nil || ui.Focused() != "" || closed != 1 {
		t.Fatal("menu removal left input or notification state")
	}
}

func TestComponentUpdateSkipsRemovedControllers(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	first, err := ui.AddToaster(ToasterOptions{ID: "first"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := ui.AddToaster(ToasterOptions{ID: "second"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = first.Add(ToastOptions{Title: "Remove next controller", Duration: time.Second, OnDismiss: func() {
		if err := ui.Remove("second"); err != nil {
			t.Error(err)
		}
	}})
	if err != nil {
		t.Fatal(err)
	}
	dismissed := 0
	_, err = second.Add(ToastOptions{Title: "Removed during update", Duration: time.Second, OnDismiss: func() { dismissed++ }})
	if err != nil {
		t.Fatal(err)
	}
	ui.Update(2 * time.Second)
	if len(second.State()) != 0 || dismissed != 1 {
		t.Fatal("removed controller ran again or retained state")
	}
}

func TestRemoveActiveDragEmitsCanceledEndAfterDetaching(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	ended := 0
	w := &Widget{ID: "drag", Kind: ButtonKind, Bounds: Rect{20, 20, 100, 40}, Draggable: true, OnEvent: func(e Event) {
		if e.Type == DragEnd {
			ended++
			if !e.Value.(DragEvent).Cancelled {
				t.Fatal("removal dropped active drag")
			}
			if _, exists := ui.Lookup("drag"); exists {
				t.Fatal("drag callback ran before source detached")
			}
		}
	}}
	if err := ui.Add(w); err != nil {
		t.Fatal(err)
	}
	ui.PointerDown(30, 30)
	ui.PointerMove(60, 60)
	if _, active := ui.DragState(); !active {
		t.Fatal("drag fixture did not start")
	}
	if err := ui.Remove("drag"); err != nil {
		t.Fatal(err)
	}
	if _, active := ui.DragState(); active || ended != 1 {
		t.Fatal("removing drag source did not cancel exactly once")
	}
}

func TestUpdateInvalidatesVisibleAnimationAndCaret(t *testing.T) {
	ui := NewUI()
	spinner := &Widget{ID: "spinner", Kind: SpinnerKind, Bounds: Rect{W: 20, H: 20}}
	if err := ui.Add(spinner); err != nil {
		t.Fatal(err)
	}
	if !ui.Update(0) {
		t.Fatal("visible spinner must schedule its first frame")
	}
	if !ui.Update(20 * time.Millisecond) {
		t.Fatal("spinner animation did not request repaint")
	}
	spinner.Hidden = true
	if ui.Update(40 * time.Millisecond) {
		t.Fatal("hidden spinner requested repaint")
	}
	otp := &Widget{ID: "otp", Kind: InputOTPKind, Bounds: Rect{W: 200, H: 36}}
	if err := ui.Add(otp); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus("otp"); err != nil {
		t.Fatal(err)
	}
	if !ui.Update(490 * time.Millisecond) {
		t.Fatal("newly focused caret did not request its first frame")
	}
	if !ui.Update(500 * time.Millisecond) {
		t.Fatal("caret blink did not request repaint")
	}
}
