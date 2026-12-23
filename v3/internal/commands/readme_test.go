package commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/debug"
	"github.com/wailsapp/wails/v3/internal/flags"
)

// experimentalDocs holds the FluidUI guide, which the repository's README points testers
// to and whose tagged blocks are compiled, and Constructor's guide in pages beside it.
var (
	experimentalDocs = filepath.Join("..", "..", "..", "docs", "mpress", "content", "experimental")
	gpuDocs          = filepath.Join(experimentalDocs, "fluidui")
	constructorDocs  = filepath.Join(experimentalDocs, "constructor")
)

// gpuGuideText is the FluidUI guide's pages, one after another. Motion, in a folder of
// its own, has its own tagged blocks and its own test.
func gpuGuideText(t *testing.T) string {
	t.Helper()
	pages, err := filepath.Glob(filepath.Join(gpuDocs, "*.md"))
	if err != nil || len(pages) < 2 {
		t.Fatalf("the FluidUI guide has no pages: %v %v", pages, err)
	}
	var text strings.Builder
	for _, page := range pages {
		data, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		text.WriteString(docText(data))
		text.WriteString("\n")
	}
	return text.String()
}

// guidePages are the two guides' pages, by the address each is served at.
func guidePages(t *testing.T) map[string]string {
	t.Helper()
	pages := map[string]string{}
	for _, guide := range []string{"fluidui", "constructor"} {
		err := filepath.WalkDir(filepath.Join(experimentalDocs, guide), func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(path) != ".md" {
				return err
			}
			rel, _ := filepath.Rel(experimentalDocs, path)
			address := "/experimental/" + strings.TrimSuffix(filepath.ToSlash(rel), ".md") + "/"
			pages[strings.TrimSuffix(address, "index/")] = path
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return pages
}

// readmeBlock finds a block of Go that follows a line <!-- compile: name -->, on its
// own or as the code of an @explained block.
var readmeBlock = regexp.MustCompile("(?s)<!-- compile: ([a-z]+) -->\n(?:@explained\n)?```go\n(.*?)```\n")

// explainedMark is an @explained block's note number at the end of a line of code,
// which the page shows as a marker and is not part of the program.
var explainedMark = regexp.MustCompile(`(?m)[ \t]*// \(\d+\)$`)

func readmeCode(t *testing.T) map[string]string {
	t.Helper()
	blocks := map[string]string{}
	for _, match := range readmeBlock.FindAllStringSubmatch(gpuGuideText(t), -1) {
		blocks[match[1]] = explainedMark.ReplaceAllString(match[2], "")
	}
	for _, name := range []string{"hello", "notes", "rows", "theme", "windows", "beyond", "motion", "background", "layout", "state", "events", "screens", "components"} {
		if blocks[name] == "" {
			t.Fatalf("the FluidUI guide has no block tagged %q, and only tagged blocks are compiled", name)
		}
	}
	return blocks
}

func TestReadmeTaggedBlocksAreComplete(t *testing.T) {
	blocks := readmeCode(t)
	if !strings.Contains(blocks["notes"], "func main() {") {
		t.Fatal("the notes app has no main, so the tutorial's file is not the whole file")
	}
	example, err := os.ReadFile(filepath.Join("..", "fluidui", "examples", "notes", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if docText(example) != blocks["notes"] {
		t.Fatal("the notes tutorial and internal/fluidui/examples/notes/main.go have drifted")
	}
}

// readmeAnchor is the anchor GitHub gives a heading.
func readmeAnchor(heading string) string {
	heading = strings.ToLower(strings.TrimSpace(heading))
	heading = regexp.MustCompile("[^a-z0-9 _-]").ReplaceAllString(heading, "")
	return strings.ReplaceAll(heading, " ", "-")
}

func TestReadmeAnchorsLeadSomewhere(t *testing.T) {
	pages := guidePages(t)
	anchors, texts := map[string]map[string]bool{}, map[string]string{}
	for page, path := range pages {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		texts[page] = regexp.MustCompile("(?s)```.*?```").ReplaceAllString(string(data), "")
		anchors[page] = map[string]bool{}
		for _, heading := range regexp.MustCompile(`(?m)^#{1,6} (.+)$`).FindAllStringSubmatch(texts[page], -1) {
			anchors[page][readmeAnchor(heading[1])] = true
		}
	}
	found := 0
	for page, text := range texts {
		// A link in the page, or to a heading on another of the guides' pages.
		for _, link := range regexp.MustCompile(`\]\((/experimental/(?:fluidui|constructor)/(?:[a-z-]+/)*)?#([^)]+)\)`).FindAllStringSubmatch(text, -1) {
			found++
			target := link[1]
			if target == "" {
				target = page
			}
			if _, known := anchors[target]; !known {
				t.Errorf("%s links to %s, which is no page", pages[page], target)
			} else if !anchors[target][link[2]] {
				t.Errorf("%s links to %s#%s, which is no heading", pages[page], target, link[2])
			}
		}
	}
	if found == 0 {
		t.Fatal("no links found: the pattern is wrong")
	}
}

// The tutorial cannot rot: this does what its reader does, with what the guide says.
func TestReadmeCodeBuildsAndRuns(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles the toolkit")
	}
	if _, err := os.Stat(filepath.Join("..", "fluidui", "gpu")); err != nil {
		t.Skip("the renderer is not prepared in this checkout: " + err.Error())
	}
	if runtime.GOOS != "darwin" && runtime.GOOS != "windows" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("wails3 shot needs a desktop session here")
	}
	blocks := readmeCode(t)
	cleanGit(t)
	sum, err := os.ReadFile(filepath.Join(debug.LocalModulePath, "v3", "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	project := initNative(t, t.TempDir(), func(options *flags.Init) {
		options.TemplateName, options.NoGit = "fluid-starter", true
	})
	if err := os.WriteFile(filepath.Join(project, "go.sum"), sum, 0o644); err != nil {
		t.Fatal(err)
	}
	write := func(name, source string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(project, name), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	goTool := func(args ...string) {
		t.Helper()
		cmd := exec.Command("go", args...)
		cmd.Dir = project
		cmd.Env = childGoEnv()
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, visibleBuildOutput(string(output)))
		}
	}
	shot := func() {
		t.Helper()
		out := filepath.Join(t.TempDir(), "shot.png")
		if err := Shot(&ShotOptions{Out: out}); err != nil {
			t.Fatal(err)
		}
		if info, err := os.Stat(out); err != nil || info.Size() == 0 {
			t.Fatalf("no picture: %v", err)
		}
	}

	generated, err := os.ReadFile(filepath.Join(project, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if docText(generated) != blocks["hello"] {
		t.Fatalf("the FluidUI guide and the fluid-starter template disagree. wails3 init makes:\n%s", generated)
	}
	shot()

	write("main.go", blocks["notes"])
	write("notes_test.go", readmeNotesTest)
	write("shared_windows_test.go", readmeSharedWindows)
	write("shared_other_test.go", readmeSharedOther)
	goTool("test", ".")
	shot()

	before, _, found := strings.Cut(blocks["notes"], "func main() {")
	if !found {
		t.Fatal("the notes app has no main")
	}
	write("main.go", strings.Replace(before, "pkg/fluidui\"\n", "pkg/fluidui\"\n\t\"github.com/wailsapp/wails/v3/pkg/fluidui/skins\"\n", 1)+blocks["theme"])
	for _, name := range []string{"notes_test.go", "shared_windows_test.go", "shared_other_test.go"} {
		if err := os.Remove(filepath.Join(project, name)); err != nil {
			t.Fatal(err)
		}
	}
	goTool("build", "-o", filepath.Join(t.TempDir(), "themed"), ".")

	write("main.go", blocks["windows"])
	goTool("build", "-o", filepath.Join(t.TempDir(), "windows"), ".")

	write("main.go", blocks["beyond"])
	goTool("build", "-o", filepath.Join(t.TempDir(), "beyond"), ".")

	write("main.go", blocks["motion"])
	goTool("build", "-o", filepath.Join(t.TempDir(), "motion"), ".")
	shot()

	write("main.go", blocks["rows"])
	goTool("build", "-o", filepath.Join(t.TempDir(), "rows"), ".")
	shot()

	write("main.go", blocks["background"])
	goTool("build", "-o", filepath.Join(t.TempDir(), "background"), ".")
	shot()

	// The programs in the guides to building the interface.
	for _, name := range []string{"layout", "state", "events", "screens", "components"} {
		write("main.go", blocks[name])
		goTool("build", "-o", filepath.Join(t.TempDir(), name), ".")
	}
}

// readmeNotesTest presses the buttons of the guide's notes app, with no window.
// readmeSharedWindows reads a file the way other systems do, so that the program can
// replace it meanwhile, which Go's own os.ReadFile does not allow on Windows.
const readmeSharedWindows = `package main

import (
	"io"
	"os"
	"syscall"
)

func readShared(name string) ([]byte, error) {
	path, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	handle, err := syscall.CreateFile(path, syscall.GENERIC_READ, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: name, Err: err}
	}
	file := os.NewFile(uintptr(handle), name)
	defer file.Close()
	return io.ReadAll(file)
}
`

const readmeSharedOther = `//go:build !windows

package main

import "os"

func readShared(name string) ([]byte, error) { return os.ReadFile(name) }
`

const readmeNotesTest = `package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestNotes(t *testing.T) {
	folder := t.TempDir()
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(name, folder)
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "wails-notes", "notes.json")
	open := func() *fluidui.UI {
		t.Helper()
		view := fluidui.NewUI()
		view.Viewport = fluidui.Rect{W: 900, H: 600}
		if err := view.AddTree(notes()); err != nil {
			t.Fatal(err)
		}
		view.OnActionError = func(failure *fluidui.ActionError) bool {
			t.Error(failure)
			return true
		}
		t.Cleanup(view.Close)
		return view
	}
	view := open()
	settle := func(what string, done func() bool) {
		t.Helper()
		for start := time.Now(); ; time.Sleep(time.Millisecond) {
			view.Flush()
			if err := view.Layout(view.Viewport); err != nil {
				t.Fatal(err)
			}
			if done() {
				return
			}
			if time.Since(start) > 10*time.Second {
				t.Fatalf("timed out waiting for %s", what)
			}
		}
	}
	press := func(id string) { view.Dispatch(fluidui.Event{ID: id, Type: fluidui.Click}) }
	enter := func(id, text string) {
		if err := view.Focus("new"); err != nil { // a focused field keeps what it holds
			t.Fatal(err)
		}
		view.Dispatch(fluidui.Event{ID: id, Type: fluidui.Change, Value: text})
		view.Flush()
	}
	text := func(id string) string {
		widget, ok := view.Lookup(id)
		if !ok {
			t.Fatalf("no widget %q", id)
		}
		return widget.Text
	}
	stored := func(want ...string) func() bool {
		return func() bool {
			// The app replaces the file as the test reads it. Windows refuses both while
			// the other has the file, unless the reader shares it as readShared does,
			// and even then an open can meet the moment of replacing: look again.
			// The app's own rename fails too if it meets this read, and the save is lost.
			// The app writes notes.json.tmp first and renames it over notes.json last, so
			// on Windows skip a look while that file exists. A save that starts after the
			// check can still meet the read, but its write comes before its rename, and
			// the read is shorter. Nothing public waits for Keep, so this is as close as
			// a test of the guide's app can get.
			if runtime.GOOS == "windows" {
				if _, err := os.Stat(file + ".tmp"); err == nil {
					return false
				}
			}
			var notes []Note
			data, err := readShared(file)
			if errors.Is(err, fs.ErrNotExist) {
				data, err = []byte("null"), nil
			}
			if err != nil && runtime.GOOS == "windows" {
				return false
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(data, &notes); err != nil {
				t.Fatal(err)
			}
			titles := make([]string, len(notes))
			for i, note := range notes {
				titles[i] = note.Title
			}
			return slices.Equal(titles, want)
		}
	}
	shown := func(id string) func() bool { return func() bool { return view.Visible(id) } }
	hidden := func(id string) func() bool { return func() bool { return !view.Visible(id) } }

	settle("the hint", func() bool { return view.Visible("nothing") && !view.Visible("note") })
	press("new")
	settle("the form", shown("note"))

	press("save")
	settle("an empty title to be refused", shown("title::error"))
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("an empty title was saved: %v", err)
	}

	enter("title-input", "First")
	enter("body-input", "Hello")
	press("save")
	settle("the first note", stored("First"))
	settle("the count", func() bool { return text("count") == "1 note" })

	press("new")
	settle("a clean form", func() bool { return text("title-input") == "" })
	enter("title-input", "First") // two notes may share a title: a note's ID is what identifies it
	press("save")
	settle("the second note", stored("First", "First"))
	enter("title-input", "Second")
	press("save")
	settle("the same note again", stored("First", "Second"))

	settle("the rows", shown("notes:row:0"))
	if err := view.Focus("notes:row:0"); err != nil {
		t.Fatal(err)
	}
	if err := view.KeyDownWithModifiers(fluidui.KeyEnter, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	settle("the note to open", func() bool { return text("title-input") == "First" && text("body-input") == "Hello" })
	enter("title-input", "Renamed")
	press("save")
	settle("the rename", stored("Renamed", "Second"))
	press("delete")
	settle("the delete", stored("Second"))
	settle("the form to go", hidden("note"))

	view = open()
	settle("the note after a restart", func() bool { return text("count") == "1 note" })
}
`
