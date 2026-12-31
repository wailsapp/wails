package constructor

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestSettingsAreKeptAndReadBack(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := e.SetSettingsFile(path); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(e.settings, DefaultSettings()) {
		t.Fatalf("no file is not the defaults: %+v", e.settings)
	}
	e.changeSettings(func(s *Settings) { s.Look, s.TextScale, s.EditorFontSize, s.HoverValues = lookClassic, 1.15, 16, false })
	read, err := LoadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	if read.Look != lookClassic || read.TextScale != 1.15 || read.EditorFontSize != 16 || read.HoverValues {
		t.Fatalf("read back %+v", read)
	}
	if e.UI.TextScale() != 1.15 {
		t.Fatalf("text scale is %v", e.UI.TextScale())
	}
}

func TestSettingsOutOfRangeAreTheDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"look":"neon","appearance":"purple","textScale":9,"editorFontSize":200,"gradients":false}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := LoadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	want := DefaultSettings()
	want.Gradients = false // in range, kept
	if !reflect.DeepEqual(s, want) {
		t.Fatalf("got %+v, want %+v", s, want)
	}
}

func TestTheLookChangesTheChrome(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	e.ChooseAppearance(true)
	e.ApplySettings(Settings{Look: lookDigitalWales, Appearance: "dark", TextScale: 1})
	wales := e.themeTarget.Background
	e.ApplySettings(Settings{Look: lookClassic, Appearance: "dark", TextScale: 1})
	if e.themeTarget.Background == wales {
		t.Fatal("Classic kept the Digital Wales background")
	}
	if e.branded() {
		t.Fatal("Classic is still branded")
	}
}

func TestTheSettingsDialogOpensOnTheSettings(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	e.settings.Look = lookClassic
	e.RunMenuCommand("settings")
	if got := e.widgets[settingID("look")].Choice; got != lookClassic {
		t.Fatalf("look shows %q", got)
	}
	if !e.widgets[settingID("gradients")].Disabled {
		t.Fatal("gradients can be turned on in the Classic look")
	}
	e.widgets[settingID("hover")].OnEvent(fluidui.Event{Type: fluidui.Change, Value: false})
	if e.settings.HoverValues {
		t.Fatal("the switch did not change the setting")
	}
}
