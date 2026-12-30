package fluidui

import "testing"

func TestComboboxFocusCallbacksKeepRedirectedFocus(t *testing.T) {
	for _, phase := range []struct {
		name string
		call int
	}{{"initial", 1}, {"popup return", 2}} {
		for _, destination := range []string{"button", "combobox"} {
			t.Run(phase.name+"/"+destination, func(t *testing.T) {
				ui, w := comboboxFixture(t)
				other := &Widget{ID: "other", Kind: ButtonKind, Bounds: Rect{500, 20, 200, 36}}
				if destination == "combobox" {
					other.Kind = ComboboxKind
					other.Combobox = &ComboboxOptions{Options: []ComboboxOption{{Value: "choice"}}}
				}
				addWidget(t, ui, other)
				calls := 0
				ui.OnEvent = func(e Event) {
					if e.Type != Focus || e.ID != w.ID+"::input" {
						return
					}
					calls++
					if calls != phase.call {
						return
					}
					if destination == "combobox" {
						if err := ui.OpenCombobox(other.ID); err != nil {
							t.Fatal(err)
						}
					} else {
						ui.setFocus(other, true)
					}
				}
				if err := ui.OpenCombobox(w.ID); err != nil {
					t.Fatal(err)
				}
				wantFocus := other.ID
				if destination == "combobox" {
					wantFocus += "::input"
					if !other.Open || ui.topOverlay() != ui.byID[other.ID+"::popover"] {
						t.Fatal("redirected combobox popup was overwritten")
					}
				}
				if ui.focused != wantFocus || w.Open || ui.byID[w.ID+"::popover"].Open {
					t.Fatalf("callback result overwritten: focus=%q, original open=%v", ui.focused, w.Open)
				}
			})
		}
	}
}

func TestComboboxUnavailableFocusCallbacksDismissAndReleaseFocus(t *testing.T) {
	for _, phase := range []struct {
		name string
		call int
	}{{"initial", 1}, {"popup return", 2}} {
		for _, unavailable := range []string{"hidden", "disabled"} {
			t.Run(phase.name+"/"+unavailable, func(t *testing.T) {
				ui, w := comboboxFixture(t)
				calls := 0
				ui.OnEvent = func(e Event) {
					if e.Type == Focus && e.ID == w.ID+"::input" {
						calls++
						if calls == phase.call {
							w.Hidden = unavailable == "hidden"
							w.Disabled = unavailable == "disabled"
						}
					}
				}
				if err := ui.OpenCombobox(w.ID); err != nil {
					t.Fatal(err)
				}
				if w.Open || ui.focused != "" || ui.byID[w.ID+"::popover"].Open || len(ui.overlays) != 0 {
					t.Fatalf("unavailable owner retained interaction: focus=%q, open=%v, overlays=%v", ui.focused, w.Open, ui.overlays)
				}
			})
		}
	}
}

func TestComboboxCloseCallbackKeepsNewModalFocus(t *testing.T) {
	ui, w := comboboxFixture(t)
	modal := &Widget{ID: "dialog", Kind: DialogKind, Bounds: Rect{100, 100, 320, 240}}
	addWidget(t, ui, modal)
	if err := ui.OpenCombobox(w.ID); err != nil {
		t.Fatal(err)
	}
	w.OnEvent = func(e Event) {
		if e.Type == OpenChange && e.Value == false {
			if err := ui.OpenOverlay(modal.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	w.Disabled = true
	if err := ui.CloseCombobox(w.ID); err != nil {
		t.Fatal(err)
	}
	if w.Open || !modal.Open || !ui.descendant(ui.byID[ui.focused], modal.ID) || ui.topOverlay() != modal {
		t.Fatalf("closing callback's modal/focus was lost: focus=%q", ui.focused)
	}
}
