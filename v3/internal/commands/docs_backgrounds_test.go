package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/debug"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

func backgroundsGuide(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "mpress", "content", "experimental", "fluidui", "backgrounds.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Each view in the backgrounds guide and Constructor's guide has to pass the checks a
// project does.
func TestBackgroundViewsAreValid(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join(constructorDocs, "more.md"))
	if err != nil {
		t.Fatal(err)
	}
	blocks := append(viewBlock.FindAllStringSubmatch(backgroundsGuide(t), -1), viewBlock.FindAllStringSubmatch(string(readme), -1)...)
	found := 0
	for _, block := range blocks {
		var node viewdoc.Node
		if err := json.Unmarshal([]byte(block[2]), &node); err != nil {
			t.Fatalf("%s: %v", block[1], err)
		}
		if node.Style["background"] == "" {
			continue
		}
		found++
		for _, issue := range viewdoc.ValidateNode(&node) {
			t.Errorf("%s: %+v", block[1], issue)
		}
	}
	if found < 4 {
		t.Fatalf("only %d backgrounds in view blocks", found)
	}
}

// Every Go block in the guide is a function that returns an element, and setup is the
// whole program around them, as in the motion guide.
func TestBackgroundsGuideBuildsAndMounts(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles the toolkit")
	}
	if _, err := os.Stat(filepath.Join("..", "fluidui", "gpu")); err != nil {
		t.Skip("the renderer is not prepared in this checkout: " + err.Error())
	}
	blocks, programs := map[string]string{}, map[string]string{}
	var order []string
	for _, match := range readmeBlock.FindAllStringSubmatch(backgroundsGuide(t), -1) {
		if match[1] != "setup" && strings.HasPrefix(match[2], "package main") {
			programs[match[1]] = match[2] // a whole application, built on its own below
			continue
		}
		blocks[match[1]] = match[2]
		if match[1] != "setup" {
			order = append(order, match[1])
		}
	}
	if blocks["setup"] == "" || len(order) < 8 {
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
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

var _ color.NRGBA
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
	"image"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestMount(t *testing.T) {
	var err error
	if photo, err = fluidui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	paper = photo
	for name, element := range map[string]func() fluidui.Element{
`+mounts.String()+`	} {
		t.Run(name, func(t *testing.T) {
			screen := fluidui.NewUI()
			t.Cleanup(screen.Close)
			if err := screen.AddTree(element()); err != nil {
				t.Fatal(err)
			}
			if err := screen.Layout(fluidui.Rect{W: 900, H: 700}); err != nil {
				t.Fatal(err)
			}
		})
	}
}
`)
	cmd := exec.Command("go", "test", ".")
	cmd.Dir = project
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, visibleBuildOutput(string(output)))
	}
	// Each whole application builds, in a folder of its own with an images folder for
	// one that embeds it, as a reader's would have.
	if programs["embedded"] == "" {
		t.Fatal("the guide has no application that embeds its images")
	}
	for name, source := range programs {
		folder := filepath.Join(project, "programs", name)
		if err := os.MkdirAll(filepath.Join(folder, "images"), 0o755); err != nil {
			t.Fatal(err)
		}
		write(filepath.Join("programs", name, "main.go"), source)
		picture := image.NewRGBA(image.Rect(0, 0, 8, 8))
		var jpg, pngData bytes.Buffer
		if err := jpeg.Encode(&jpg, picture, nil); err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(&pngData, picture); err != nil {
			t.Fatal(err)
		}
		write(filepath.Join("programs", name, "images", "photo.jpg"), jpg.String())
		write(filepath.Join("programs", name, "images", "paper.png"), pngData.String())
		build := exec.Command("go", "build", "-o", filepath.Join(t.TempDir(), name), "./programs/"+name)
		build.Dir = project
		build.Env = cmd.Env
		if output, err := build.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", name, err, visibleBuildOutput(string(output)))
		}
	}
}
