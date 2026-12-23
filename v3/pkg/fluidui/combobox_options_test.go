package fluidui

import "testing"

func TestSetComboboxOptionsReplacesLiveSuggestions(t *testing.T) {
	ui, w := comboboxFixture(t)
	w.Combobox.AutoHighlight = true
	if err := ui.OpenCombobox(w.ID); err != nil {
		t.Fatal(err)
	}
	options := []ComboboxOption{
		{Value: "tokyo", Text: "Tokyo, Japan", Keywords: []string{"japan"}},
		{Value: "paris", Text: "Paris, France"},
	}
	if err := ui.SetComboboxOptions(w.ID, options); err != nil {
		t.Fatal(err)
	}
	state, err := ui.ComboboxState(w.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !state.Open || len(state.VisibleValues) != 2 || state.VisibleValues[0] != "tokyo" || state.VisibleValues[1] != "paris" {
		t.Fatalf("dynamic options = %+v", state)
	}
	if state.Highlighted != "tokyo" {
		t.Fatalf("auto-highlight = %q", state.Highlighted)
	}
	if err := ui.SetComboboxOptions(w.ID, []ComboboxOption{{Value: "paris", Text: "Paris, France"}}); err != nil {
		t.Fatal(err)
	}
	state, _ = ui.ComboboxState(w.ID)
	if state.Highlighted != "paris" || len(state.VisibleValues) != 1 {
		t.Fatalf("replaced highlight = %+v", state)
	}
}

func TestSetComboboxOptionsValidation(t *testing.T) {
	ui, w := comboboxFixture(t)
	if err := ui.SetComboboxOptions(w.ID, []ComboboxOption{{Value: "", Text: "Empty"}}); err == nil {
		t.Fatal("empty option value was accepted")
	}
	if err := ui.SetComboboxOptions(w.ID, []ComboboxOption{{Value: "a"}, {Value: "a"}}); err == nil {
		t.Fatal("duplicate option value was accepted")
	}
	if err := ui.SetComboboxSelection(w.ID, "svelte"); err != nil {
		t.Fatal(err)
	}
	if err := ui.SetComboboxOptions(w.ID, []ComboboxOption{{Value: "a", Text: "A"}}); err != nil {
		t.Fatal(err)
	}
	state, _ := ui.ComboboxState(w.ID)
	if state.Value != "" {
		t.Fatalf("removed selection = %+v", state)
	}
}
