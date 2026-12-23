package constructor

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestFontNamesAreSpacedAndSplit(t *testing.T) {
	for name, want := range map[string][2]string{"FiraCode-Regular": {"Fira Code", "regular"}, "Cantarell-VF": {"Cantarell", "vf"}, "JetBrainsMono[wght]": {"Jet Brains Mono", ""}, "IBMPlexMono-Regular": {"IBM Plex Mono", "regular"}} {
		family, style := splitFontName(name)
		if got := spacedName(family); got != want[0] || style != want[1] {
			t.Errorf("%s: %q %q, want %q %q", name, got, style, want[0], want[1])
		}
	}
}

// A font's own tables say what it is: the bundled code font is fixed pitch, the
// bundled interface font variable, and both are TrueType outlines.
func TestFontTablesSayWhatAFontIs(t *testing.T) {
	dir := t.TempDir()
	for _, file := range []string{"Inter.ttf", "IoskeleyMonoTerm-Regular.ttf", "IoskeleyMonoTerm-SemiBold.ttf"} {
		data, err := os.ReadFile(filepath.Join("..", "assets", file))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, file), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if facts := fontTables(filepath.Join(dir, "Inter.ttf")); !facts.variable || facts.fixedPitch || !facts.glyf {
		t.Fatalf("Inter: %+v", facts)
	}
	if facts := fontTables(filepath.Join(dir, "IoskeleyMonoTerm-Regular.ttf")); !facts.fixedPitch || !facts.glyf {
		t.Fatalf("Ioskeley: %+v", facts)
	}
	found := scanFonts([]string{dir})
	if len(found.code) != 1 || found.code[0].Label != "Ioskeley Mono Term" || filepath.Base(found.code[0].bold) != "IoskeleyMonoTerm-SemiBold.ttf" {
		t.Fatalf("code fonts %+v", found.code)
	}
	if len(found.ui) != 1 || found.ui[0].Label != "Inter" {
		t.Fatalf("interface fonts %+v", found.ui)
	}
	s := DefaultSettings()
	s.CodeFont, s.InterfaceFont = found.code[0].Value, fontManrope
	face, code, _ := s.fontData()
	if len(face) == 0 || len(code) == 0 {
		t.Fatal("the chosen fonts were not read")
	}
	if face, code, bold := DefaultSettings().fontData(); face != nil || code != nil || bold != nil {
		t.Fatal("the defaults replaced Constructor's own fonts")
	}
}

func TestTheSettingsDialogOffersFonts(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	e.showSettings()
	if w := e.widgets[settingID("uifont")]; w == nil || len(w.Options) < 2 || w.Choice != fontInter {
		t.Fatalf("interface font row %+v", w)
	}
	if w := e.widgets[settingID("codefont")]; w == nil || w.Choice != fontIoskeley {
		t.Fatalf("code font row %+v", w)
	}
}
