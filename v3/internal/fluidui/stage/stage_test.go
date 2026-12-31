package stage

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestNativeApplicationShortcutsAreMapped(t *testing.T) {
	for native, logical := range map[gpu.Key]fluidui.Key{gpu.KeyS: fluidui.KeyS, gpu.KeyD: fluidui.KeyD} {
		found := false
		for _, key := range keys {
			if key.native == native && key.logical == logical {
				found = true
			}
		}
		if !found {
			t.Errorf("native shortcut %v missing logical mapping %q", native, logical)
		}
	}
}

func TestKeysAreListedOnce(t *testing.T) {
	seen := map[gpu.Key]bool{}
	for _, key := range keys {
		if seen[key.native] {
			t.Errorf("native key %v is listed more than once", key.native)
		}
		seen[key.native] = true
	}
}

func TestRepeatKeyWaits400Milliseconds(t *testing.T) {
	for _, tc := range []struct {
		elapsed, previous time.Duration
		want              bool
	}{
		{0, 0, false}, {399 * time.Millisecond, 390 * time.Millisecond, false},
		{400 * time.Millisecond, 399 * time.Millisecond, true},
		{408 * time.Millisecond, 400 * time.Millisecond, false},
		{434 * time.Millisecond, 425 * time.Millisecond, true},
		{time.Second, time.Second, false}, {time.Second, 2 * time.Second, false},
	} {
		if got := repeatKey(fluidui.KeyLeft, tc.elapsed, tc.previous); got != tc.want {
			t.Errorf("elapsed %s previous %s: got %v want %v", tc.elapsed, tc.previous, got, tc.want)
		}
	}
}

func TestRepeatKeyMaintainsCadenceAcrossUpdateRates(t *testing.T) {
	for _, tps := range []int{20, 30, 50, 59, 60, 120, 144, 240} {
		first, count := 0, 0
		for ticks := 1; ticks <= 3*tps; ticks++ {
			if !repeatKey(fluidui.KeyRight, time.Duration(ticks-1)*time.Second/time.Duration(tps), time.Duration(max(0, ticks-2))*time.Second/time.Duration(tps)) {
				continue
			}
			if first == 0 {
				first = ticks
			}
			if ticks < first+tps {
				count++
			}
		}
		if float64(first-1)/float64(tps) < .4 {
			t.Errorf("TPS %d repeats too early at tick %d", tps, first)
		}
		if want := min(30, tps); count != want {
			t.Errorf("TPS %d: %d repeats in one second, want %d", tps, count, want)
		}
	}
}

func TestRepeatKeyLimitsRepeatsToMovementAndDeletion(t *testing.T) {
	repeated := map[fluidui.Key]bool{
		fluidui.KeyLeft: true, fluidui.KeyRight: true, fluidui.KeyUp: true, fluidui.KeyDown: true,
		fluidui.KeyHome: true, fluidui.KeyEnd: true, fluidui.KeyPageUp: true, fluidui.KeyPageDown: true,
		fluidui.KeyBackspace: true, fluidui.KeyDelete: true,
	}
	for _, key := range keys {
		if got := repeatKey(key.logical, 400*time.Millisecond, 390*time.Millisecond); got != repeated[key.logical] {
			t.Errorf("key %q repeat = %v", key.logical, got)
		}
	}
	for _, key := range []fluidui.Key{fluidui.KeyA, fluidui.KeyC, fluidui.KeyV, fluidui.KeyX, fluidui.KeyY, fluidui.KeyZ, fluidui.KeyTab, fluidui.KeyEnter, fluidui.KeySpace, fluidui.KeyEscape} {
		for ticks := 1; ticks < 300; ticks++ {
			if repeatKey(key, time.Duration(ticks)*time.Second/60, time.Duration(ticks-1)*time.Second/60) {
				t.Errorf("activation/shortcut key %q repeated at tick %d", key, ticks)
				break
			}
		}
	}
}

func TestNativeTextDispatchKeepsAltGrAndOptionCharacters(t *testing.T) {
	for _, tc := range []struct {
		name string
		mods fluidui.Modifiers
		text string
		want string
	}{
		{"plain", fluidui.Modifiers{}, "a雪", "a雪"},
		{"shift", fluidui.Modifiers{Shift: true}, "A", "A"},
		{"control shortcut", fluidui.Modifiers{Control: true}, "c", ""},
		{"meta shortcut", fluidui.Modifiers{Meta: true}, "v", ""},
		{"altgr", fluidui.Modifiers{Control: true, Alt: true}, "€", "€"},
		{"option composition", fluidui.Modifiers{Alt: true}, "é", "é"},
		{"meta with option", fluidui.Modifiers{Meta: true, Alt: true}, "x", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := fluidui.NewUI()
			w := &fluidui.Widget{ID: "text", Kind: fluidui.InputKind}
			if err := app.Add(w); err != nil {
				t.Fatal(err)
			}
			app.KeyDown(fluidui.KeyTab, false)
			dispatchTextInput(app, []rune(tc.text), tc.mods)
			if w.Text != tc.want {
				t.Fatalf("text = %q, want %q", w.Text, tc.want)
			}
		})
	}
}

func TestNativeSelectTypeaheadExcludesModifierShortcuts(t *testing.T) {
	for _, mods := range []fluidui.Modifiers{{Control: true}, {Meta: true}, {Alt: true}, {Control: true, Alt: true}} {
		app := fluidui.NewUI()
		w := &fluidui.Widget{ID: "select", Kind: fluidui.SelectKind, Choice: "a", Options: []fluidui.SelectOption{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}}
		if err := app.Add(w); err != nil {
			t.Fatal(err)
		}
		if err := app.Focus(w.ID); err != nil {
			t.Fatal(err)
		}
		dispatchTextInput(app, []rune("b"), mods)
		if w.Choice != "a" {
			t.Fatalf("modifier shortcut changed the select: %+v", mods)
		}
		dispatchTextInput(app, []rune("B"), fluidui.Modifiers{Shift: true})
		if w.Choice != "b" {
			t.Fatal("Shift prevented ordinary typeahead")
		}
	}
}
