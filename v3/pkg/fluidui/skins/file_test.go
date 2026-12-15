package skins

import (
	"image/color"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/viewimport"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const brand = `{
  "extends": "australis",
  "tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
  "light": { "background": { "$type": "color", "$value": "#fafaf9" } },
  "dark": { "background": "#0c0a09", "primary": "#a78bfa" },
  "metrics": { "buttonHeight": 44, "controlRadius": { "$value": { "value": 12, "unit": "px" } } },
  "motion": { "control": "200ms", "theme": "0.5s" }
}`

func TestThemeFileChangesOnlyWhatItNames(t *testing.T) {
	family, err := ParseTheme("brand", []byte(brand))
	if err != nil {
		t.Fatal(err)
	}
	base, _ := Lookup(Australis)
	if want := (color.NRGBA{0x6d, 0x28, 0xd9, 0xff}); family.Light.Primary != want || family.Light.Ring != want {
		t.Fatalf("primary %v ring %v", family.Light.Primary, family.Light.Ring)
	}
	if family.Dark.Primary != (color.NRGBA{0xa7, 0x8b, 0xfa, 0xff}) || family.Dark.Ring != family.Dark.Primary {
		t.Fatalf("dark did not override tokens: %v ring %v", family.Dark.Primary, family.Dark.Ring)
	}
	if family.Light.Radius != 14 || family.Light.Background != (color.NRGBA{0xfa, 0xfa, 0xf9, 0xff}) {
		t.Fatalf("light %+v", family.Light)
	}
	if family.Light.Foreground != base.Light.Foreground {
		t.Fatal("an unnamed token changed")
	}
	if !family.Dark.Dark || family.Light.Dark {
		t.Fatal("appearance changed")
	}
	metrics := family.Skin.Metrics()
	if metrics.ButtonHeight != 44 || metrics.ControlRadius != 12 {
		t.Fatalf("metrics %+v", metrics)
	}
	motion := family.Skin.Motion()
	if motion.Control.Duration != .2 || motion.Theme.Duration != .5 {
		t.Fatalf("motion %+v", motion)
	}
	if _, pure := family.Skin.(interface{ PaintsOnlyFromArguments() }); !pure {
		t.Fatal("a pure base should keep its paint reuse")
	}
	if fluidui.DefaultMotion().Control.Duration == .2 {
		t.Fatal("the base motion must not be changed")
	}
}

func TestResolveReadsProjectThemes(t *testing.T) {
	files := fstest.MapFS{"views/themes/brand.theme.json": {Data: []byte(brand)}}
	family, err := Resolve(files, "views", "brand")
	if err != nil || family.Name != "brand" {
		t.Fatalf("%+v %v", family, err)
	}
	if family, err := Resolve(files, "views", Borealis); err != nil || family.Name != Borealis {
		t.Fatal("built-in family should not need a file")
	}
	if _, err := Resolve(files, "views", "missing"); err == nil || !strings.Contains(err.Error(), "views/themes/missing.theme.json") {
		t.Fatalf("err = %v, want the file to add", err)
	}
}

// A theme built on Borealis must keep the skin's own selection painting, or a
// toggle group gains a second highlight under any custom theme.
func TestFileSkinKeepsTheBaseSelectionPainting(t *testing.T) {
	family, err := ParseTheme("x", []byte(`{"extends": "borealis"}`))
	if err != nil {
		t.Fatal(err)
	}
	owner, ok := family.Skin.(fluidui.SelectionIndicatorSkin)
	if !ok || !owner.OwnsSelectionIndicator(fluidui.ToggleGroupKind) || !owner.OwnsSelectionIndicator(fluidui.TabKind) {
		t.Fatal("the file skin lost the base's selection painting")
	}
	if family, _ = ParseTheme("y", []byte(`{"extends": "australis"}`)); family.Skin.(fluidui.SelectionIndicatorSkin).OwnsSelectionIndicator(fluidui.TabKind) {
		t.Fatal("australis does not paint its own selection")
	}
}

func TestThemeErrorsNameTheSectionThatIsWrong(t *testing.T) {
	for name, test := range map[string]struct{ theme, want string }{
		"shared token":     {`{"tokens":{"primry":"#000000"}}`, "tokens: unknown token"},
		"shared bad value": {`{"tokens":{"primary":"nope"}}`, "tokens: primary"},
		"light token":      {`{"light":{"primry":"#000000"}}`, "light: unknown token"},
		"dark token":       {`{"dark":{"primry":"#000000"}}`, "dark: unknown token"},
		"suggestion":       {`{"tokens":{"primry":"#000000"}}`, "did you mean primary?"},
		"misspelt section": {`{"tokenz":{}}`, "did you mean tokens?"},
		"line and column":  {"{\n  \"tokens\": {,\n  }}", "line 2, column 14"},
		"truncated":        {"{\n  \"tokens\": {", "line 2, column 14"},
		"trailing text":    {"{\n  \"tokens\": {}\n}\n}", "line 4, column 1"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ParseTheme("x", []byte(test.theme))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
		})
	}
}

func TestThemeFileErrorsTeachTheFormat(t *testing.T) {
	for name, test := range map[string]struct{ theme, want string }{
		"unknown color":   {`{"tokens":{"primry":"#000"}}`, "use one of"},
		"unknown metric":  {`{"metrics":{"buttonHight":1}}`, "buttonHeight"},
		"unknown motion":  {`{"motion":{"contrl":1}}`, "control"},
		"bad color":       {`{"tokens":{"primary":"blue"}}`, "#rrggbb"},
		"short hex":       {`{"tokens":{"primary":"#12"}}`, "#rrggbb"},
		"alias cycle":     {`{"tokens":{"primary":"{ring}","ring":"{primary}"}}`, "alias cycle"},
		"missing alias":   {`{"tokens":{"primary":"{nope}"}}`, "not set here"},
		"unknown extends": {`{"extends":"gtk"}`, "unknown family"},
		"unknown section": {`{"colors":{}}`, "colors"},
		"bad radius":      {`{"tokens":{"radius":"wide"}}`, "radius"},
		"bad chart":       {`{"tokens":{"chart9":"#000"}}`, "chart1"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ParseTheme("x", []byte(test.theme))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
		})
	}
}

func TestImporterKnowsEveryColorToken(t *testing.T) {
	if !slices.Equal(viewimport.ColorTokens, ColorTokens()) {
		t.Fatalf("importer %v\ntoolkit  %v", viewimport.ColorTokens, ColorTokens())
	}
}

func TestImportedThemeLoads(t *testing.T) {
	theme, err := viewimport.ImportTheme(`:root { --primary: oklch(0.205 0 0); --ring: var(--primary); --radius: 0.5rem; }
.dark { --primary: oklch(0.922 0 0); --border: oklch(1 0 0 / 10%); }`, Australis)
	if err != nil {
		t.Fatal(err)
	}
	family, err := ParseTheme("imported", theme.File)
	if err != nil {
		t.Fatalf("%s: %v", theme.File, err)
	}
	if family.Dark.Border.A != 0x1a || family.Light.Radius != 8 {
		t.Fatalf("%+v", family.Dark.Border)
	}
}

func TestUnknownFamilyListsProjectThemes(t *testing.T) {
	files := fstest.MapFS{"views/themes/ocean.theme.json": {Data: []byte(`{}`)}, "views/themes/notes.txt": {}}
	want := "use one of borealis, australis, ocean, or add views/themes/ocen.theme.json; did you mean ocean?"
	if _, err := Resolve(files, "views", "ocen"); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("err = %v", err)
	}
	if _, err := Resolve(fstest.MapFS{}, ".", "borealsi"); err == nil || !strings.Contains(err.Error(), "did you mean borealis?") {
		t.Fatalf("err = %v", err)
	}
	if got := Families(files, "views"); !slices.Equal(got, []string{Borealis, Australis, "ocean"}) {
		t.Fatal(got)
	}
}

func TestThemeNamesAreCheckedBeforeTheirValues(t *testing.T) {
	for name, test := range map[string]struct{ theme, want string }{
		"radius":  {`{"tokens":{"radus":"8px"}}`, "did you mean radius?"},
		"color":   {`{"tokens":{"primry":"blue"}}`, "did you mean primary?"},
		"alias":   {`{"tokens":{"primary":"#000000","ring":"{primry}"}}`, "did you mean primary?"},
		"extends": {`{"extends":"australsi"}`, "did you mean australis?"},
		"metric":  {`{"metrics":{"":1}}`, "unknown token"},
		"motion":  {`{"motion":{"":1}}`, "unknown token"},
		"empty":   {`{"tokens":{"":"#000000"}}`, "unknown token"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ParseTheme("x", []byte(test.theme))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("err = %v, want %q", err, test.want)
			}
		})
	}
}
