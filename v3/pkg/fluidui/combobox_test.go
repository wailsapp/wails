package fluidui

import (
	"fmt"
	"math"
	"reflect"
	"testing"
)

func comboboxFixture(t *testing.T) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	ui.Viewport = Rect{W: 772, H: 636}
	w := &Widget{ID: "framework", Kind: ComboboxKind, Bounds: Rect{32, 92, 280, 36}, Combobox: &ComboboxOptions{ShowClear: true, Options: []ComboboxOption{
		{Value: "next", Text: "Next.js"},
		{Value: "svelte", Text: "Svelte", Keywords: []string{"compiler"}},
		{Value: "nuxt", Text: "Nuxt.js", Disabled: true},
		{Value: "vue", Text: "Vue.js"},
	}}}
	addWidget(t, ui, w)
	return ui, w
}

func TestComboboxGeneratedEditorPreservesPresentation(t *testing.T) {
	u := NewUI()
	r, _ := componentRenderer(t, NeutralLight())
	frames := 0
	w := &Widget{ID: "styled", Kind: ComboboxKind, Size: 13, Bounds: Rect{W: 200, H: 32}, Combobox: &ComboboxOptions{},
		PaintFrame: func(*Renderer, *Widget, ControlState) bool { frames++; return true }}
	if err := u.Add(w); err != nil {
		t.Fatal(err)
	}
	u.Draw(r)
	input := u.byID["styled::input"]
	if input.Size != 13 || u.textPresentationFor(input).fontSize != 13 || frames != 1 {
		t.Fatalf("generated editor lost presentation: size=%g measured=%g frames=%d", input.Size, u.textPresentationFor(input).fontSize, frames)
	}
	if err := u.Focus(input.ID); err != nil {
		t.Fatal(err)
	}
	u.TextInput("native editing")
	if input.Text != "native editing" {
		t.Fatalf("custom presentation replaced editing: %q", input.Text)
	}
}

func comboboxPoint(t *testing.T, ui *UI, w *Widget, value string) (float64, float64) {
	t.Helper()
	b := ui.worldBounds(ui.byID[w.ID+"::popover"])
	c := w.Combobox.model.Command
	for _, row := range c.rows {
		if c.Items[row.item].ID == value {
			return b.X + 20, b.Y + row.y - c.scrollY + row.height/2
		}
	}
	t.Fatalf("missing result %q", value)
	return 0, 0
}

func TestComboboxDraftSelectionEscapeAndClear(t *testing.T) {
	ui, w := comboboxFixture(t)
	var changes []ComboboxSelection
	w.OnEvent = func(e Event) {
		if e.Type == Change {
			changes = append(changes, e.Value.(ComboboxSelection))
		}
	}
	if err := ui.SetComboboxSelection(w.ID, "svelte"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyTab, false)
	_ = ui.OpenCombobox(w.ID)
	state, _ := ui.ComboboxState(w.ID)
	if state.Query != "Svelte" || len(state.VisibleValues) != 4 || state.Highlighted != "svelte" {
		t.Fatalf("opening a committed value should show all choices: %+v", state)
	}
	_ = ui.KeyDownWithModifiers(KeyA, Modifiers{Control: true})
	ui.TextInput("NEXT")
	state, _ = ui.ComboboxState(w.ID)
	if state.Value != "svelte" || state.Query != "NEXT" || state.Highlighted != "" || !reflect.DeepEqual(state.VisibleValues, []string{"next"}) || len(changes) != 1 {
		t.Fatalf("draft query changed committed value: %+v events=%v", state, changes)
	}
	ui.KeyDown(KeyEscape, false)
	state, _ = ui.ComboboxState(w.ID)
	if state.Open || state.Query != "Svelte" || state.Value != "svelte" || ui.focused != w.ID+"::input" {
		t.Fatalf("Escape did not restore label and input focus: %+v focus=%q", state, ui.focused)
	}
	ui.KeyDown(KeyEscape, false)
	state, _ = ui.ComboboxState(w.ID)
	if state.Value != "" || state.Query != "" || len(changes) != 2 {
		t.Fatalf("closed Escape should clear selection: %+v", state)
	}
}

func TestComboboxKeyboardSkipsDisabledPreservesCaretAndCommits(t *testing.T) {
	ui, w := comboboxFixture(t)
	commits := 0
	w.OnEvent = func(e Event) {
		if e.Type == Commit {
			commits++
			if w.Open || ui.focused != w.ID+"::input" {
				t.Fatal("commit callback observed stale popup or focus")
			}
		}
	}
	ui.KeyDown(KeyTab, false)
	for _, step := range []struct {
		key   Key
		value string
	}{{KeyDown, "next"}, {KeyDown, "svelte"}, {KeyDown, "vue"}, {KeyDown, "next"}, {KeyUp, "vue"}} {
		ui.KeyDown(step.key, false)
		state, _ := ui.ComboboxState(w.ID)
		if state.Highlighted != step.value || ui.focused != w.ID+"::input" || state.Value != "" {
			t.Fatalf("%s: %+v focus=%q", step.key, state, ui.focused)
		}
	}
	ui.KeyDown(KeyEnter, false)
	if w.Combobox.Selected != "vue" || commits != 1 {
		t.Fatalf("Enter failed to commit: value=%q commits=%d", w.Combobox.Selected, commits)
	}
	ui.KeyDown(KeyDown, false)
	if w.Combobox.model.Command.Selected != "vue" {
		t.Fatal("opening arrow skipped committed value")
	}
	ui.KeyDown(KeyHome, false)
	input := ui.byID[w.ID+"::input"]
	if input.cursor != 0 || w.Combobox.model.Command.Selected != "vue" {
		t.Fatal("Home should move the input caret, not list highlight")
	}
	ui.KeyDown(KeyEnd, false)
	if input.cursor != len([]rune(input.Text)) {
		t.Fatal("End did not move input caret")
	}
	w.Combobox.DisableLoop = true
	ui.KeyDown(KeyDown, false)
	if w.Combobox.model.Command.Selected != "vue" {
		t.Fatal("DisableLoop did not clamp navigation")
	}
}

func TestComboboxPointerCaptureDisabledRowsAndClear(t *testing.T) {
	ui, w := comboboxFixture(t)
	input := ui.worldBounds(ui.byID[w.ID+"::input"])
	ui.PointerDown(input.X+20, input.Y+18)
	ui.PointerUp(input.X+20, input.Y+18)
	if !w.Open || ui.focused != w.ID+"::input" {
		t.Fatal("input click did not open editable combobox")
	}
	x, y := comboboxPoint(t, ui, w, "svelte")
	x2, y2 := comboboxPoint(t, ui, w, "vue")
	ui.PointerDown(x, y)
	ui.PointerUp(x2, y2)
	if w.Combobox.Selected != "" || !w.Open {
		t.Fatal("mismatched pointer release committed an option")
	}
	x, y = comboboxPoint(t, ui, w, "nuxt")
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if w.Combobox.Selected != "" {
		t.Fatal("disabled option was selected")
	}
	ui.PointerMove(x2, y2)
	if w.Combobox.model.Command.Selected != "vue" {
		t.Fatal("hover did not highlight enabled option")
	}
	ui.PointerDown(x2, y2)
	ui.PointerUp(x2, y2)
	if w.Combobox.Selected != "vue" || w.Open || ui.focused != w.ID+"::input" {
		t.Fatal("completed click did not select and restore focus")
	}
	clear := ui.byID[w.ID+"::clear"]
	b := ui.worldBounds(clear)
	if clear.Hidden || !ui.byID[w.ID+"::trigger"].Hidden {
		t.Fatal("clear control did not replace trigger")
	}
	ui.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	ui.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	if w.Combobox.Selected != "" || w.Combobox.Query != "" || ui.focused != w.ID+"::input" {
		t.Fatal("clear did not clear value while retaining input focus")
	}
}

func TestComboboxClipboardEmptyAndCustomFiltering(t *testing.T) {
	ui, w := comboboxFixture(t)
	ui.Clipboard = &testTextClipboard{text: "compiler"}
	ui.KeyDown(KeyTab, false)
	_ = ui.KeyDownWithModifiers(KeyV, Modifiers{Control: true})
	state, _ := ui.ComboboxState(w.ID)
	if !state.Open || !reflect.DeepEqual(state.VisibleValues, []string{"svelte"}) {
		t.Fatalf("paste did not filter via keyword: %+v", state)
	}
	_ = ui.KeyDownWithModifiers(KeyZ, Modifiers{Control: true})
	if w.Combobox.Query != "" || len(w.Combobox.model.Command.visible) != 4 {
		t.Fatal("query undo did not restore results")
	}
	ui.TextInput("zzz")
	state, _ = ui.ComboboxState(w.ID)
	ui.KeyDown(KeyDown, false)
	ui.KeyDown(KeyEnter, false)
	if len(state.VisibleValues) != 0 || state.Highlighted != "" || w.Combobox.Selected != "" || !w.Open {
		t.Fatalf("empty results allowed a selection: %+v", state)
	}
	w.Combobox.Filter = func(option ComboboxOption, query string) bool { return option.Value == "vue" && query == "zzz" }
	state, _ = ui.ComboboxState(w.ID)
	if !reflect.DeepEqual(state.VisibleValues, []string{"vue"}) {
		t.Fatalf("custom filter not applied: %+v", state)
	}
	w.Combobox.AutoHighlight = true
	_ = ui.SetComboboxQuery(w.ID, " zzz ")
	if w.Combobox.model.Command.Selected != "vue" {
		t.Fatal("AutoHighlight did not select first enabled match")
	}
	state.VisibleValues[0] = "corrupted"
	state, _ = ui.ComboboxState(w.ID)
	if state.VisibleValues[0] != "vue" {
		t.Fatal("state snapshot shared internal results")
	}
}

func TestComboboxScrollCollisionAndDynamicChoices(t *testing.T) {
	ui, w := comboboxFixture(t)
	w.Bounds = Rect{310, 215, 190, 36}
	ui.Viewport = Rect{W: 510, H: 270}
	w.Combobox.MaxHeight = 100
	w.Combobox.Options = nil
	for index := 0; index < 30; index++ {
		w.Combobox.Options = append(w.Combobox.Options, ComboboxOption{Value: fmt.Sprintf("%02d", index), Text: fmt.Sprintf("Option %02d", index)})
	}
	_ = ui.OpenCombobox(w.ID)
	popup := ui.worldBounds(ui.byID[w.ID+"::popover"])
	if popup.Y+popup.H > w.Bounds.Y || popup.X+popup.W > ui.Viewport.W-8 || popup.H != 100 {
		t.Fatalf("popup did not flip/fit: %+v", popup)
	}
	ui.KeyDown(KeyUp, false)
	c := w.Combobox.model.Command
	if c.Selected != "29" || c.scrollY <= 0 {
		t.Fatalf("last row was not revealed: highlight=%q scroll=%g", c.Selected, c.scrollY)
	}
	ui.Wheel(popup.X+10, popup.Y+10, 0, -10000)
	if c.scrollY != 0 {
		t.Fatalf("wheel did not clamp to list start: %g", c.scrollY)
	}
	ui.Wheel(popup.X+10, popup.Y+10, 0, 10000)
	if c.scrollY != c.contentHeight-popup.H {
		t.Fatalf("wheel did not clamp to list end: %g", c.scrollY)
	}
	w.Combobox.Options[29].Disabled = true
	ui.KeyDown(KeyEnter, false)
	if w.Combobox.Selected != "" {
		t.Fatal("stale highlighted row committed a newly disabled option")
	}
	w.Combobox.Options = []ComboboxOption{{Value: "replacement", Text: "New label"}}
	state, _ := ui.ComboboxState(w.ID)
	if !reflect.DeepEqual(state.VisibleValues, []string{"replacement"}) || state.Highlighted != "" {
		t.Fatalf("options replacement retained stale results: %+v", state)
	}
}

func TestComboboxFocusOutsideDismissalAndUnavailableCleanup(t *testing.T) {
	ui, w := comboboxFixture(t)
	other := &Widget{ID: "other", Kind: ButtonKind, Bounds: Rect{500, 20, 120, 36}}
	addWidget(t, ui, other)
	clicks := 0
	other.OnEvent = func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}
	_ = ui.OpenCombobox(w.ID)
	ui.KeyDown(KeyTab, false)
	if w.Open || ui.focused != other.ID {
		t.Fatalf("Tab did not leave popup and skip auxiliary buttons: open=%v focus=%q", w.Open, ui.focused)
	}
	_ = ui.OpenCombobox(w.ID)
	ui.PointerDown(520, 35)
	ui.PointerUp(520, 35)
	if w.Open || clicks != 0 || ui.focused != w.ID+"::input" {
		t.Fatal("outside dismissal activated underlying button or lost input focus")
	}
	_ = ui.OpenCombobox(w.ID)
	x, y := comboboxPoint(t, ui, w, "svelte")
	ui.PointerDown(x, y)
	w.Disabled = true
	ui.layoutComboboxes()
	if w.Open || ui.captured != "" || ui.focused != "" {
		t.Fatalf("disabled combobox retained popup/capture/focus: open=%v capture=%q focus=%q", w.Open, ui.captured, ui.focused)
	}
	if err := ui.OpenCombobox(w.ID); err == nil {
		t.Fatal("disabled combobox opened")
	}
}

func TestComboboxReentrantCallbacksRespectFinalState(t *testing.T) {
	ui, w := comboboxFixture(t)
	w.OnEvent = func(e Event) {
		if e.Type == OpenChange && e.Value == true {
			_ = ui.CloseCombobox(w.ID)
		}
	}
	_ = ui.OpenCombobox(w.ID)
	if w.Open || len(ui.overlays) != 0 || ui.focused != w.ID+"::input" {
		t.Fatal("opening callback dismissal was overwritten")
	}
	w.OnEvent = nil
	_ = ui.OpenCombobox(w.ID)
	w.OnEvent = func(e Event) {
		if e.Type == Change && e.Value.(ComboboxSelection).Value == "next" {
			_ = ui.SetComboboxSelection(w.ID, "vue")
			_ = ui.OpenCombobox(w.ID)
		}
	}
	ui.KeyDown(KeyDown, false)
	ui.KeyDown(KeyEnter, false)
	if !w.Open || w.Combobox.Selected != "vue" || w.Combobox.Query != "Vue.js" || ui.focused != w.ID+"::input" {
		t.Fatal("selection callback's replacement/open state was overwritten")
	}
}

func TestComboboxValidationAndProgrammaticAPI(t *testing.T) {
	for _, options := range []*ComboboxOptions{
		{Options: []ComboboxOption{{Value: ""}}},
		{Options: []ComboboxOption{{Value: "same"}, {Value: "same"}}},
		{Selected: "missing"}, {MaxHeight: -1}, {MaxHeight: math.NaN()},
	} {
		ui := NewUI()
		if err := ui.Add(&Widget{ID: "bad", Kind: ComboboxKind, Combobox: options}); err == nil || len(ui.widgets) != 0 {
			t.Fatal("invalid combobox partially registered")
		}
	}
	ui, w := comboboxFixture(t)
	if err := ui.SetComboboxSelection(w.ID, "nuxt"); err == nil {
		t.Fatal("programmatic disabled selection accepted")
	}
	if err := ui.SetComboboxSelection(w.ID, "missing"); err == nil {
		t.Fatal("programmatic unknown selection accepted")
	}
	if err := ui.SetComboboxQuery("missing", "x"); err == nil {
		t.Fatal("missing combobox accepted query")
	}
	if _, err := ui.ComboboxState("missing"); err == nil {
		t.Fatal("missing combobox returned state")
	}
	addWidget(t, ui, &Widget{ID: "collision::input", Kind: LabelKind})
	before := len(ui.widgets)
	if err := ui.Add(&Widget{ID: "collision", Kind: ComboboxKind}); err == nil || len(ui.widgets) != before {
		t.Fatal("generated ID collision partially registered")
	}
}

func TestComboboxAnchorClicksAndOverlayBoundaries(t *testing.T) {
	ui, w := comboboxFixture(t)
	_ = ui.SetComboboxSelection(w.ID, "svelte")
	_ = ui.OpenCombobox(w.ID)
	input := ui.worldBounds(ui.byID[w.ID+"::input"])
	ui.PointerDown(input.X+20, input.Y+18)
	ui.PointerUp(input.X+20, input.Y+18)
	if !w.Open || ui.focused != w.ID+"::input" {
		t.Fatal("clicking the editable anchor dismissed its own popup")
	}
	_ = ui.CloseCombobox(w.ID)
	foreign := &Widget{ID: "foreign", Kind: PopoverKind, Bounds: Rect{500, 100, 100, 100}}
	addWidget(t, ui, foreign)
	_ = ui.OpenOverlay(foreign.ID)
	ui.PointerDown(input.X+20, input.Y+18)
	ui.PointerUp(input.X+20, input.Y+18)
	if foreign.Open || w.Open {
		t.Fatal("outside dismissal leaked through to open an underlying combobox")
	}
	modal := &Widget{ID: "modal", Kind: DialogKind, Bounds: Rect{400, 100, 250, 200}, HideClose: true}
	addWidget(t, ui, modal)
	_ = ui.OpenOverlay(modal.ID)
	if err := ui.OpenCombobox(w.ID); err == nil || w.Open {
		t.Fatal("a combobox outside the active modal opened")
	}
	ui.PointerDown(input.X+20, input.Y+18)
	ui.PointerUp(input.X+20, input.Y+18)
	if w.Open {
		t.Fatal("pointer opened combobox behind the modal")
	}
}

// On a phone, a finger that picks an option puts the keyboard away; a mouse keeps
// focus in the input, to type again.
func TestComboboxFingerPickDismissesTheKeyboard(t *testing.T) {
	ui, w := comboboxFixture(t)
	ui.SetHostTextEditing(hostKey, true)
	if err := ui.OpenCombobox(w.ID); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus(w.ID + "::input"); err != nil {
		t.Fatal(err)
	}
	x, y := comboboxPoint(t, ui, w, "vue")
	ui.TouchDown(x, y)
	ui.TouchUp(x, y)
	if w.Combobox.Selected != "vue" || w.Open || ui.focused != "" {
		t.Fatalf("selected %q open %v focus %q", w.Combobox.Selected, w.Open, ui.focused)
	}

	if err := ui.OpenCombobox(w.ID); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus(w.ID + "::input"); err != nil {
		t.Fatal(err)
	}
	x, y = comboboxPoint(t, ui, w, "svelte")
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if w.Combobox.Selected != "svelte" || ui.focused != w.ID+"::input" {
		t.Fatalf("a mouse pick: selected %q focus %q", w.Combobox.Selected, ui.focused)
	}
}
