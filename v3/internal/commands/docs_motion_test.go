package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/debug"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

var (
	motionPages = []string{"index", "enter-and-exit", "transitions", "morphing", "scenes", "text-and-effects", "views"}
	viewBlock   = regexp.MustCompile("(?s)<!-- view: ([a-z]+) -->\n```json\n(.*?)```\n")
)

// docText is a page of the docs with its lines ended by \n, as the blocks' patterns expect,
// whatever line endings the checkout (git's autocrlf on Windows) gave the file.
func docText(data []byte) string {
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

func motionPage(t *testing.T, page string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "mpress", "content", "experimental", "fluidui", "motion", page+".md"))
	if err != nil {
		t.Fatal(err)
	}
	return docText(data)
}

// Every block in the motion guide is a function that returns an element, and setup is
// the whole program around them. This builds them in the project wails3 init makes, and
// mounts each in a UI with no window, so an example cannot rot or fail at AddTree.
func TestMotionGuideBuildsAndMounts(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles the toolkit")
	}
	if _, err := os.Stat(filepath.Join("..", "fluidui", "gpu")); err != nil {
		t.Skip("the renderer is not prepared in this checkout: " + err.Error())
	}
	blocks := map[string]string{}
	var order []string
	for _, page := range motionPages {
		for _, match := range readmeBlock.FindAllStringSubmatch(motionPage(t, page), -1) {
			if blocks[match[1]] != "" {
				t.Fatalf("two blocks are tagged %q", match[1])
			}
			blocks[match[1]] = match[2]
			if match[1] != "setup" {
				order = append(order, match[1])
			}
		}
	}
	if blocks["setup"] == "" || len(order) < 15 {
		t.Fatalf("the guide has too few tagged blocks: %v", order)
	}
	cleanGit(t)
	sum, err := os.ReadFile(filepath.Join(debug.LocalModulePath, "v3", "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	project := initNative(t, t.TempDir(), func(options *flags.Init) {
		options.TemplateName, options.NoGit = "fluid-starter", true
	})
	write := func(name, source string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(project, name), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.sum", string(sum))
	write("main.go", blocks["setup"])
	const header = `package main

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

var _ = animations.NewProps
var _ fluidui.Element

`
	var mounts strings.Builder
	for _, name := range order {
		if !strings.Contains(blocks[name], "func "+name+"() fluidui.Element {") {
			t.Fatalf("block %q is not func %s() fluidui.Element", name, name)
		}
		write("block_"+name+".go", header+blocks[name])
		fmt.Fprintf(&mounts, "\t\t%q: %s,\n", name, name)
	}
	write("guide_test.go", `package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestMount(t *testing.T) {
	for name, element := range map[string]func() fluidui.Element{
`+mounts.String()+`	} {
		t.Run(name, func(t *testing.T) {
			screen = fluidui.NewUI()
			screen.Viewport = fluidui.Rect{W: 900, H: 700}
			t.Cleanup(screen.Close)
			if err := screen.AddTree(element()); err != nil {
				t.Fatal(err)
			}
			for range 3 {
				screen.Flush()
				if err := screen.Layout(screen.Viewport); err != nil {
					t.Fatal(err)
				}
				screen.AnimationTime += .05
				screen.StepEffects()
			}
		})
	}
	screen = fluidui.NewUI()
	if err := screen.AddTree(content()); err != nil {
		t.Fatal(err)
	}
}
`)
	// A tour that hangs fails in minutes, and go test prints every goroutine.
	cmd := exec.Command("go", "test", "-timeout=2m", ".")
	cmd.Dir = project
	cmd.Env = childGoEnv()
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, visibleBuildOutput(string(output)))
	}
}

// The tour is what a tester is told to run, so it has to build as wails3 init makes it,
// open every page, and draw with wails3 shot.
func TestMotionTourBuildsAndRuns(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles the toolkit")
	}
	if _, err := os.Stat(filepath.Join("..", "fluidui", "gpu")); err != nil {
		t.Skip("the renderer is not prepared in this checkout: " + err.Error())
	}
	cleanGit(t)
	sum, err := os.ReadFile(filepath.Join(debug.LocalModulePath, "v3", "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	project := initNative(t, t.TempDir(), func(options *flags.Init) {
		options.TemplateName, options.NoGit = "fluid-motion", true
	})
	if err := os.WriteFile(filepath.Join(project, "go.sum"), sum, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "tour_test.go"), []byte(`package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestPages(t *testing.T) {
	tr := &tour{screen: fluidui.NewUI()}
	tr.screen.Viewport = fluidui.Rect{W: 980, H: 640}
	t.Cleanup(tr.screen.Close)
	if err := tr.screen.AddTree(tr.content()); err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{"presets", "presence", "transitions", "morphs", "structure", "words", "particles"} {
		tr.screen.Dispatch(fluidui.Event{ID: "rail::item:" + page, Type: fluidui.Click})
		for range 3 {
			tr.screen.Flush()
			if err := tr.screen.Layout(tr.screen.Viewport); err != nil {
				t.Fatal(err)
			}
			tr.screen.AnimationTime += .05
			tr.screen.StepEffects()
		}
		if !tr.screen.Visible(page + "-page") {
			t.Fatalf("the %s page did not open", page)
		}
	}
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	// A tour that hangs fails in minutes, and go test prints every goroutine.
	cmd := exec.Command("go", "test", "-timeout=2m", ".")
	cmd.Dir = project
	cmd.Env = childGoEnv()
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, visibleBuildOutput(string(output)))
	}
	if err := os.Remove(filepath.Join(project, "tour_test.go")); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "darwin" && runtime.GOOS != "windows" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return
	}
	t.Chdir(project)
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "-mod=mod")
	out := filepath.Join(t.TempDir(), "shot.png")
	if err := Shot(&ShotOptions{Out: out}); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(out); err != nil || info.Size() == 0 {
		t.Fatalf("no picture: %v", err)
	}
}

// The JSON in the guide is held to what wails3 edit check holds a file to.
func TestMotionGuideViewsValidate(t *testing.T) {
	page := motionPage(t, "views")
	matches := viewBlock.FindAllStringSubmatch(page, -1)
	if len(matches) < 4 {
		t.Fatalf("the guide has %d tagged views", len(matches))
	}
	for _, match := range matches {
		var node viewdoc.Node
		if err := json.Unmarshal([]byte(match[2]), &node); err != nil {
			t.Fatalf("%s: %v", match[1], err)
		}
		if issues := viewdoc.ValidateNode(&node); len(issues) != 0 {
			t.Errorf("%s: %+v", match[1], issues)
		}
	}
	// What the guide lists is what a file can say.
	catalog := viewdoc.MotionCatalog()
	for _, key := range []string{"properties", "eases", "springs", "effects", "stateEases"} {
		for _, name := range catalog[key].([]string) {
			if !strings.Contains(page, "`"+name+"`") {
				t.Errorf("the guide does not list the %s %q", key, name)
			}
		}
	}
	if !slices.Contains(catalog["keys"].([]string), "states") {
		t.Fatal("the catalogue has no states")
	}
}
