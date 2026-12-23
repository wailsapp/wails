//go:build ios

package systemprefs

import (
	"os"
	"runtime"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// UIKit is read on the main thread, which only the test binary's main goroutine
// has, so the read happens before the tests run.
func init() { runtime.LockOSThread() }

var onMain struct {
	p   fluidui.SystemPreferences
	err error
}

func TestMain(m *testing.M) {
	onMain.p, onMain.err = Read()
	os.Exit(m.Run())
}

func TestReadOnTheMainThread(t *testing.T) {
	p, err := onMain.p, onMain.err
	if err != nil {
		t.Fatal(err)
	}
	want := fluidui.PreferenceColorScheme | fluidui.PreferenceReducedMotion | fluidui.PreferenceHighContrast | fluidui.PreferenceTextScale | fluidui.PreferenceLocale | fluidui.PreferenceWeekStart
	if p.Known&want != want {
		t.Fatalf("known=%b, want at least %b", p.Known, want)
	}
	if p.TextScale < .5 || p.TextScale > 4 || p.Locale == "" {
		t.Fatalf("p=%+v", p)
	}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestReadOffTheMainThread(t *testing.T) {
	done := make(chan error)
	go func() { _, err := Read(); done <- err }()
	if err := <-done; err == nil {
		t.Fatal("UIKit was read off the main thread")
	}
}

func TestStringsRoundTrip(t *testing.T) {
	if got := goString(nsString("雪 en-AU")); got != "雪 en-AU" {
		t.Fatalf("got %q", got)
	}
	if goString(0) != "" {
		t.Fatal("nil string")
	}
}
