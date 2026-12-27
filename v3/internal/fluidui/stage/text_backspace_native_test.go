package stage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"os"
	"testing"
)

type textBackspaceNativeState struct {
	Text          string
	Anchor, Caret int
}

type textBackspaceNativeCase struct {
	Name string
	textBackspaceNativeState
	Want   textBackspaceNativeState
	Pixels bool
}

func TestTextBackspaceNativeEditorStateAndPixels(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native backward-deletion checks")
	}
	cases := textBackspaceNativeCases(t)
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for _, scale := range []float64{1, 2} {
			for _, kind := range []fluidui.Kind{fluidui.InputKind, fluidui.TextareaKind} {
				t.Run(fmt.Sprintf("dark-%t/%gx/%s", theme.Dark, scale, kind), func(t *testing.T) {
					f := newTextGraphemeNative(t, theme, scale, kind)
					reference := newTextGraphemeNative(t, theme, scale, kind)
					f.ui.FocusWidget(f.widget.ID)
					reference.ui.FocusWidget(reference.widget.ID)
					for _, tc := range cases {
						t.Run(tc.Name, func(t *testing.T) {
							assertTextBackspaceNativeCase(t, f, reference, tc)
						})
					}
					assertTextBackspaceNativeRepeatedAccents(t, f, reference)
				})
			}
		}
	}
}

func textBackspaceNativeCases(t *testing.T) []textBackspaceNativeCase {
	t.Helper()
	data, err := os.ReadFile("../../../pkg/fluidui/testdata/text-backspace.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures struct{ Cases []textBackspaceNativeCase }
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	// Inter has the Latin bases and marks. Emoji cases verify editor state
	// after native shaping, without treating missing glyphs as emoji evidence.
	names := map[string]bool{
		"accent": true, "stacked-accents": true, "precomposed": true,
		"nonemoji-selector": true, "accent-selector": true, "caret-inside-accent": true,
		"joined-modifier": false, "caret-inside-emoji": false, "caret-inside-flag": false,
	}
	cases := []textBackspaceNativeCase{{
		Name: "start-noop", Pixels: true,
		textBackspaceNativeState: textBackspaceNativeState{Text: "aez"},
		Want:                     textBackspaceNativeState{Text: "aez"},
	}}
	for _, tc := range fixtures.Cases {
		if pixels, ok := names[tc.Name]; ok {
			tc.Pixels = pixels
			cases = append(cases, tc)
			delete(names, tc.Name)
		}
	}
	if len(names) != 0 {
		t.Fatalf("shared Backspace fixtures lack cases: %v", names)
	}
	return append(cases, textBackspaceNativeCase{
		Name: "exact-reverse-rune-selection", Pixels: true,
		textBackspaceNativeState: textBackspaceNativeState{Text: "ae\u0301z", Anchor: 3, Caret: 2},
		Want:                     textBackspaceNativeState{Text: "aez", Anchor: 2, Caret: 2},
	})
}

func assertTextBackspaceNativeCase(t *testing.T, f, reference *textGraphemeNative, tc textBackspaceNativeCase) {
	t.Helper()
	f.widget.Text = tc.Text
	f.selectRunes(t, tc.Anchor, tc.Caret)
	before := f.frame()
	if tc.Name == "accent" || tc.Name == "stacked-accents" || tc.Name == "nonemoji-selector" {
		// These collapsed carets are also reachable with a real measured pointer
		// hit. Interior/explicit selections above deliberately use rune offsets.
		x := f.x(string([]rune(tc.Text)[:tc.Caret]))
		// Keep independent pointer checks outside the double-click interval.
		f.ui.AnimationTime += 1
		// Cases click near the same x in turn. Move the clock past the
		// double-click interval so each is one press, not a double-click that
		// selects the whole single-line field.
		f.ui.PointerDown(x, 38)
		f.ui.PointerUp(x, 38)
		f.expectSelection(t, tc.Anchor, tc.Caret)
	}
	changes := 0
	f.widget.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Change {
			changes++
		}
	}
	f.ui.KeyDown(fluidui.KeyBackspace, false)
	assertTextBackspaceNativeState(t, f, tc.Want)
	after := f.frame()
	if tc.Text == tc.Want.Text {
		if changes != 0 || f.ui.Undo(f.widget.ID) || !bytes.Equal(before.Pix, after.Pix) {
			t.Fatal("no-op Backspace changed native pixels, emitted Change, or created Undo")
		}
		return
	}
	if tc.Pixels {
		reference.widget.Text = tc.Want.Text
		reference.selectRunes(t, tc.Want.Anchor, tc.Want.Caret)
		if !bytes.Equal(after.Pix, reference.frame().Pix) {
			t.Fatal("Backspace left stale text or caret pixels compared with a fresh expected document")
		}
		// Removing a VS after an accent changes the document but may be wholly
		// invisible. All other Latin cases must remove a visible glyph/mark.
		if tc.Name != "accent-selector" && bytes.Equal(before.Pix, after.Pix) {
			t.Fatal("Backspace did not change visible Inter glyph pixels")
		}
		f.capture(t, "backspace-"+tc.Name+"-before", before)
		f.capture(t, "backspace-"+tc.Name+"-after", after)
	}
	if !f.ui.Undo(f.widget.ID) {
		t.Fatal("Backspace created no Undo")
	}
	assertTextBackspaceNativeState(t, f, tc.textBackspaceNativeState)
	if tc.Pixels && !bytes.Equal(before.Pix, f.frame().Pix) {
		t.Fatal("Undo did not restore the exact native document and directional selection")
	}
	if !f.ui.Redo(f.widget.ID) {
		t.Fatal("Backspace Undo created no Redo")
	}
	assertTextBackspaceNativeState(t, f, tc.Want)
	if tc.Pixels && !bytes.Equal(after.Pix, f.frame().Pix) {
		t.Fatal("Redo did not restore the exact native document and caret")
	}
	if changes != 3 {
		t.Fatalf("Backspace/Undo/Redo emitted %d changes, want 3", changes)
	}
}

func assertTextBackspaceNativeState(t *testing.T, f *textGraphemeNative, want textBackspaceNativeState) {
	t.Helper()
	if f.widget.Text != want.Text {
		t.Fatalf("Backspace text=%q, want %q", f.widget.Text, want.Text)
	}
	f.expectSelection(t, want.Anchor, want.Caret)
}

func assertTextBackspaceNativeRepeatedAccents(t *testing.T, f, reference *textGraphemeNative) {
	t.Helper()
	f.widget.Text = "ae\u0301\u0327z"
	f.selectRunes(t, 4, 4)
	f.frame()
	for i, text := range []string{"ae\u0301z", "aez", "az", "z"} {
		f.ui.KeyDown(fluidui.KeyBackspace, false)
		want := textBackspaceNativeState{Text: text, Anchor: 3 - i, Caret: 3 - i}
		assertTextBackspaceNativeState(t, f, want)
		reference.widget.Text = text
		reference.selectRunes(t, want.Anchor, want.Caret)
		if !bytes.Equal(f.frame().Pix, reference.frame().Pix) {
			t.Fatalf("repeated Backspace retained stale pixels at step %d", i)
		}
	}
}
