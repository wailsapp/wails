package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"bytes"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
	"image"
	"image/color"
	"image/png"
)

func TestLoadDocumentPreservesExistingFileAndRejectsMalformedJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "constructor.json")
	doc, err := loadDocument(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Project.Windows) == 0 {
		t.Fatal("new project has no window")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("opening new project unexpectedly wrote a file")
	}
	if err := os.WriteFile(path, []byte(`{"version":1,"broken":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadDocument(path); err == nil {
		t.Fatal("invalid project silently replaced with new project")
	}
}

func TestOptionValidation(t *testing.T) {
	valid := options{project: "p", width: 1100, height: 700}
	negative := valid
	negative.frames = -1
	if validateOptions(negative) == nil {
		t.Fatal("accepted negative frame limit")
	}
	narrow := valid
	narrow.width = 800
	if validateOptions(narrow) == nil {
		t.Fatal("accepted a window below the resize limit")
	}
	if err := validateOptions(valid); err != nil {
		t.Fatal(err)
	}
}

func TestProjectStyleMatchesTheViewFile(t *testing.T) {
	for _, test := range []struct {
		theme, family, mode string
	}{
		{"", skins.Borealis, ""},
		{`{"family":"borealis","mode":"system"}`, skins.Borealis, ""},
		{`{"family":"borealis","mode":"light"}`, skins.Borealis, "light"},
		{`{"family":"australis","mode":"dark"}`, skins.Australis, "dark"},
	} {
		project := viewdoc.NewProject()
		if test.theme != "" {
			project.Extra = map[string]json.RawMessage{"theme": json.RawMessage(test.theme)}
		}
		style, mode, err := constructor.ProjectStyle(project, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		want, _ := skins.Lookup(test.family)
		if style.Skin != want.Skin || mode != test.mode {
			t.Fatalf("%q: skin %T mode %q", test.theme, style.Skin, mode)
		}
	}
	project := viewdoc.NewProject()
	project.Extra = map[string]json.RawMessage{"theme": json.RawMessage(`{"family":"nope"}`)}
	if _, _, err := constructor.ProjectStyle(project, t.TempDir()); err == nil {
		t.Fatal("accepted an unknown family")
	}
}

func TestAPictureIsOfTheSizeAskedFor(t *testing.T) {
	opt := options{width: 1024, height: 768, output: "shot.png"}
	limitWidth, limitHeight := fitScreen(&opt, func() (int, int) { return 2560, 1400 })
	if limitWidth != 1024 || limitHeight != minHeight {
		t.Fatalf("at least %dx%d", limitWidth, limitHeight)
	}
}

func TestWindowOpensAtTheMinimumItWouldBeHeldTo(t *testing.T) {
	opt := options{width: 900, height: 600}
	limitWidth, limitHeight := fitScreen(&opt, func() (int, int) { return 2560, 1400 })
	if opt.width != limitWidth || opt.height != limitHeight {
		t.Fatalf("opens at %dx%d, held to %dx%d", opt.width, opt.height, limitWidth, limitHeight)
	}
}

func TestOnlyAutomationThatNamedASizeIgnoresTheScreen(t *testing.T) {
	for _, test := range []struct {
		opt  options
		want bool
	}{
		{options{}, false},
		{options{sizeAsked: true}, false},
		{options{mcp: "127.0.0.1:1"}, false},
		{options{mcp: "127.0.0.1:1", sizeAsked: true}, true},
	} {
		if got := ignoresScreen(test.opt); got != test.want {
			t.Errorf("%+v: ignoresScreen = %v, want %v", test.opt, got, test.want)
		}
	}
}

func TestWindowFitsTheScreenItOpensOn(t *testing.T) {
	for _, test := range []struct {
		name                      string
		screenWidth, screenHeight int
		width, height             int
		limitWidth, limitHeight   int
	}{
		{"a large screen", 2560, 1400, 1440, 900, minWidth, minHeight},
		{"smaller than the window", 1280, 700, 1280, 700, minWidth, minHeight},
		{"smaller than the minimum", 1024, 640, 1024, 640, 1024, 640},
		{"nothing known", 0, 0, 1440, 900, minWidth, minHeight},
	} {
		opt := options{width: 1440, height: 900}
		limitWidth, limitHeight := fitScreen(&opt, func() (int, int) { return test.screenWidth, test.screenHeight })
		if opt.width != test.width || opt.height != test.height || limitWidth != test.limitWidth || limitHeight != test.limitHeight {
			t.Errorf("%s: %dx%d, at least %dx%d", test.name, opt.width, opt.height, limitWidth, limitHeight)
		}
	}
}

func TestAPictureIsCutInLogicalPixels(t *testing.T) {
	frame := image.NewRGBA(image.Rect(0, 0, 200, 100))
	for x := 40; x < 200; x++ {
		for y := 0; y < 100; y++ {
			frame.Set(x, y, color.White)
		}
	}
	var data bytes.Buffer
	if err := png.Encode(&data, frame); err != nil {
		t.Fatal(err)
	}
	cut, err := cropPicture(data.Bytes(), fluidui.Rect{X: 20, W: 30, H: 10}, 100)
	if err != nil {
		t.Fatal(err)
	}
	picture, err := png.Decode(bytes.NewReader(cut))
	if err != nil {
		t.Fatal(err)
	}
	if picture.Bounds().Dx() != 60 || picture.Bounds().Dy() != 20 {
		t.Fatalf("size %v", picture.Bounds())
	}
	if _, err := cropPicture(data.Bytes(), fluidui.Rect{X: 500, W: 30, H: 10}, 100); err == nil {
		t.Fatal("cut something that is off the window")
	}
}

func TestAnAgentServerStaysOnThisComputer(t *testing.T) {
	if _, _, err := serve(&agentAutomation{}, "0.0.0.0:0", ""); err == nil {
		t.Fatal("listened on every interface")
	}
	if _, _, err := serve(&agentAutomation{}, "localhost:0", ""); err == nil {
		t.Fatal("a name can resolve anywhere")
	}
}

func TestTheAgentTokenIsKeptPrivately(t *testing.T) {
	state := t.TempDir()
	first, err := agentToken(state)
	if err != nil || len(first) != 64 {
		t.Fatalf("%q %v", first, err)
	}
	second, err := agentToken(state)
	if err != nil || second != first {
		t.Fatalf("a saved config would stop working: %q %v", second, err)
	}
	info, err := os.Stat(filepath.Join(state, "agent-token"))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", info.Mode().Perm())
	}
}
