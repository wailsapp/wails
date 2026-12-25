package stage

import (
	"errors"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
	"time"
)

func TestPreferencesLiveDeliveryPreservesStateAndRestoresPalette(t *testing.T) {
	model := fluidui.NewUI()
	input := fluidui.NewInput(fluidui.InputProps{Value: "retained draft"}).ID("input")
	if err := model.AddTree(input); err != nil {
		t.Fatal(err)
	}
	if err := model.Focus("input"); err != nil {
		t.Fatal(err)
	}
	renderer := &fluidui.Renderer{Theme: fluidui.NeutralLight()}
	binding := FollowSystemPreferences(fluidui.NeutralLight(), fluidui.NeutralDark(), fluidui.PreferenceAll)
	binding.updates = make(chan preferenceResult, 1)
	game := &Stage{UI: model, Renderer: renderer, Preferences: binding}
	first := fluidui.SystemPreferences{Known: fluidui.PreferenceAll, Dark: true, HighContrast: true, ReducedMotion: true, TextScale: 1.75, Locale: "fr-FR", Hour24: true}
	binding.updates <- preferenceResult{value: first}
	if err := game.updatePreferences(); err != nil {
		t.Fatal(err)
	}
	if !renderer.Theme.Dark || !model.ReducedMotion || renderer.TextScale() != 1.75 || model.TextScale() != 1.75 || model.Locale().Tag != "fr-FR" {
		t.Fatal("preferences not applied")
	}
	if input.Widget.Text != "retained draft" || model.Focused() != "input" {
		t.Fatal("state lost during live update")
	}
	count := game.invalidations
	if err := game.updatePreferences(); err != nil || game.invalidations != count {
		t.Fatal("unchanged settings repaint idle window")
	}
	binding.updates <- preferenceResult{value: fluidui.SystemPreferences{Known: fluidui.PreferenceHighContrast, HighContrast: false}}
	if err := game.updatePreferences(); err != nil {
		t.Fatal(err)
	}
	if renderer.Theme != fluidui.NeutralDark() || !model.ReducedMotion {
		t.Fatal("partial update lost settings or failed to restore palette")
	}
	previousLocale := model.Locale().Tag
	notice := false
	binding.OnError = func(error) { notice = true }
	bad := first
	bad.Locale = "not_a_real_locale_!"
	if err := binding.Apply(game, bad); err != nil || !notice || model.Locale().Tag != previousLocale || !model.ReducedMotion {
		t.Fatal("invalid advisory locale stopped or corrupted the application")
	}

}
func TestPreferenceWorkerCoalescesAndStops(t *testing.T) {
	calls := make(chan struct{}, 8)
	binding := FollowSystemPreferences(fluidui.NeutralLight(), fluidui.NeutralDark(), fluidui.PreferenceReducedMotion)
	binding.Interval = 250 * time.Millisecond
	binding.Read = func() (fluidui.SystemPreferences, error) {
		calls <- struct{}{}
		return fluidui.SystemPreferences{Known: fluidui.PreferenceReducedMotion, ReducedMotion: true}, nil
	}
	binding.start()
	select {
	case <-calls:
	case <-time.After(time.Second):
		t.Fatal("source never read")
	}
	binding.close()
	binding.close()
	select {
	case result := <-binding.updates:
		if !result.value.ReducedMotion {
			t.Fatal("bad snapshot")
		}
	case <-time.After(time.Second):
		t.Fatal("snapshot not delivered")
	}
	select {
	case <-calls:
		t.Fatal("closed source still polled")
	case <-time.After(300 * time.Millisecond):
	}
}

// An idle window is not woken by settings that are as they were, and is by ones that
// change, and by a source that starts to fail, or fails another way.
func TestPreferenceWorkerWakesOnlyForAChange(t *testing.T) {
	type read struct {
		dark bool
		err  error
	}
	reads := make(chan read)
	binding := FollowSystemPreferences(fluidui.NeutralLight(), fluidui.NeutralDark(), fluidui.PreferenceColorScheme)
	binding.Interval = 250 * time.Millisecond
	binding.Read = func() (fluidui.SystemPreferences, error) {
		r := <-reads
		return fluidui.SystemPreferences{Known: fluidui.PreferenceColorScheme, Dark: r.dark}, r.err
	}
	wakes := make(chan struct{}, 8)
	binding.Wake = func() { wakes <- struct{}{} }
	binding.start()
	defer close(reads)
	defer binding.close()
	failed := errors.New("no settings")
	for i, step := range []struct {
		read
		wake bool
	}{{read{dark: false}, true}, {read{dark: false}, false}, {read{dark: false}, false}, {read{dark: true}, true}, {read{err: failed}, true}, {read{err: failed}, false}, {read{err: errors.New("no settings")}, false}, {read{err: errors.New("no bus")}, true}, {read{dark: true}, false}, {read{err: failed}, true}, {read{dark: true}, false}, {read{dark: false}, true}} {
		reads <- step.read
		select {
		case <-wakes:
			if !step.wake {
				t.Fatalf("read %d woke the window for nothing", i)
			}
		case <-time.After(150 * time.Millisecond):
			if step.wake {
				t.Fatalf("read %d did not wake the window", i)
			}
		}
	}
}

func TestAChosenThemeHoldsUntilTheSystemIsFollowedAgain(t *testing.T) {
	renderer := &fluidui.Renderer{Theme: fluidui.NeutralLight()}
	binding := FollowSystemPreferences(fluidui.NeutralLight(), fluidui.NeutralDark(), fluidui.PreferenceColorScheme)
	binding.updates = make(chan preferenceResult, 1)
	game := &Stage{UI: fluidui.NewUI(), Renderer: renderer, Preferences: binding}
	deliver := func(dark bool) {
		t.Helper()
		binding.updates <- preferenceResult{value: fluidui.SystemPreferences{Known: fluidui.PreferenceColorScheme, Dark: dark}}
		if err := game.updatePreferences(); err != nil {
			t.Fatal(err)
		}
	}
	deliver(true)
	if !game.ThemeTarget().Dark {
		t.Fatal("a dark desktop was not followed")
	}
	if err := game.MorphTheme(fluidui.NeutralLight()); err != nil {
		t.Fatal(err)
	}
	deliver(false)
	deliver(true)
	if game.ThemeTarget().Dark {
		t.Fatal("the desktop took over a theme the application chose")
	}
	binding.FollowColorScheme(fluidui.NeutralLight(), fluidui.NeutralDark())
	if err := game.updatePreferences(); err != nil {
		t.Fatal(err)
	}
	if !game.ThemeTarget().Dark {
		t.Fatal("following the system again did not show what it is now")
	}
	deliver(false)
	if game.ThemeTarget().Dark {
		t.Fatal("the desktop is not followed after choosing it again")
	}
}

// The window opens in the system's dark, not light then dark: the first frame waits for
// the first reading, which the worker takes on a goroutine of its own.
func TestTheFirstFrameIsDrawnInTheSystemsAppearance(t *testing.T) {
	renderer := &fluidui.Renderer{Theme: fluidui.NeutralLight()}
	binding := FollowSystemPreferences(fluidui.NeutralLight(), fluidui.NeutralDark(), fluidui.PreferenceAll)
	binding.Read = func() (fluidui.SystemPreferences, error) {
		time.Sleep(40 * time.Millisecond) // a D-Bus round trip, say
		return fluidui.SystemPreferences{Known: fluidui.PreferenceColorScheme, Dark: true}, nil
	}
	binding.readOnlyMine = true // the worker's reading is the one waited for
	game := &Stage{UI: fluidui.NewUI(), Renderer: renderer, Preferences: binding}
	defer binding.close()
	if err := game.updatePreferences(); err != nil {
		t.Fatal(err)
	}
	if !renderer.Theme.Dark {
		t.Fatal("the first frame is light on a dark desktop")
	}
}
