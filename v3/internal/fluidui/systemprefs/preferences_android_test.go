//go:build android

package systemprefs

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestReportedPreferences(t *testing.T) {
	if _, err := Read(); err == nil {
		t.Fatal("preferences read before any report")
	}
	Report(fluidui.SystemPreferences{Known: fluidui.PreferenceColorScheme, Dark: true})
	p, err := Read()
	if err != nil || !p.Dark || p.Known != fluidui.PreferenceColorScheme {
		t.Fatalf("p=%+v err=%v", p, err)
	}
}
