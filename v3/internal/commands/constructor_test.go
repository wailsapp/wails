package commands

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/debug"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

func writeProjectFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func goMod(replace string) string {
	return "module hello\n\ngo 1.26.0\n\nrequire github.com/wailsapp/wails/v3 v3.0.0-dev\n\nreplace github.com/wailsapp/wails/v3 => " + replace + "\n"
}

func resolved(t *testing.T, path string) string {
	t.Helper()
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

func TestConstructorTargetFollowsTheBehaviourTable(t *testing.T) {
	base := resolved(t, t.TempDir())
	writeProjectFiles(t, base, map[string]string{
		"toolkit/v3/go.mod":            "module x\n",
		"project/go.mod":               goMod("../toolkit/v3"),
		"project/views/home.view.json": "{}",
		"project/views/deep/keep":      "",
		"moved/go.mod":                 goMod("../gone/v3"),
		"moved/views/home.view.json":   "{}",
		"web/go.mod":                   "module web\n",
		"web/wails.yaml":               "name: web\n",
		"module/go.mod":                "module other\n",
		"templates/go.mod":             "module site\n",
		"templates/views/index.html":   "",
		"project/nested/module/go.mod": "module nested\n",
		"empty/keep":                   "",
	})
	project := filepath.Join(base, "project")
	tests := []struct {
		name, at, path string
		start          bool
		root, view     string
		note           string
	}{
		{name: "project here", at: "project", root: project},
		{name: "project in a parent folder", at: "project/views/deep", root: project},
		{name: "a project's folder by path", at: "empty", path: "../project", root: project},
		{name: "a view file by path", at: "empty", path: "../project/views/home.view.json", root: project, view: filepath.Join(project, "views", "home.view.json")},
		{name: "any other folder", at: "empty"},
		{name: "a web project", at: "web", note: "web project"},
		{name: "a Go module with no views", at: "module", note: "no views"},
		{name: "a views folder that holds no views", at: "templates", note: "no views"},
		{name: "a module inside a project is not that project", at: "project/nested/module", note: "no views"},
		{name: "a moved toolkit", at: "moved", note: "not there"},
		{name: "--start inside a project", at: "project", start: true},
		{name: "--start beats a path", at: "empty", path: "../project", start: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(filepath.Join(base, filepath.FromSlash(tt.at)))
			found, view, err := constructorTarget(tt.path, tt.start)
			if err != nil {
				t.Fatal(err)
			}
			if found.Root != tt.root || view != tt.view {
				t.Fatalf("root = %q, view = %q", found.Root, view)
			}
			if tt.note == "" && found.Note != "" || !strings.Contains(found.Note, tt.note) {
				t.Fatalf("note = %q, want %q", found.Note, tt.note)
			}
		})
	}
}

func TestConstructorTargetRefusesWhatIsNotThere(t *testing.T) {
	t.Chdir(t.TempDir())
	if _, _, err := constructorTarget("missing", false); err == nil {
		t.Fatal("opened a path that does not exist")
	}
	if err := os.WriteFile("notes.txt", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := constructorTarget("notes.txt", false); err == nil {
		t.Fatal("opened a file that is not a view")
	}
}

func TestConstructorRefusesExtraArguments(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	err := Constructor(&ConstructorOptions{}, []string{"one", "two"}, nil)
	if err == nil || !strings.Contains(err.Error(), "usage") {
		t.Fatalf("err = %v", err)
	}
}

func TestConstructorIsBehindTheFlag(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "0")
	err := Constructor(&ConstructorOptions{}, nil, nil)
	if err == nil || !strings.Contains(err.Error(), features.FluidUIEnv) {
		t.Fatalf("err = %v", err)
	}
}

func TestToolkitChecksNameOneFixEach(t *testing.T) {
	fine := func(string) error { return nil }
	checkout := t.TempDir()
	writeProjectFiles(t, checkout, map[string]string{"v3/go.mod": "module x\n"})

	_, err := checkToolkit("", fine)
	if err == nil || !strings.Contains(err.Error(), "not built from a wails-gpu checkout") || !strings.Contains(err.Error(), "go install ./cmd/wails3") {
		t.Fatalf("no checkout: %v", err)
	}
	_, err = checkToolkit(filepath.Join(checkout, "gone"), fine)
	if err == nil || !strings.Contains(err.Error(), "not there") {
		t.Fatalf("a deleted checkout: %v", err)
	}
	failed := errors.New("an incomplete checkout")
	if _, err = checkToolkit(checkout, func(string) error { return failed }); !errors.Is(err, failed) {
		t.Fatalf("a checkout without the renderer: %v", err)
	}
	t.Setenv("PATH", t.TempDir())
	_, err = checkToolkit(checkout, fine)
	if err == nil || !strings.Contains(err.Error(), "https://go.dev/dl") {
		t.Fatalf("no Go: %v", err)
	}
}

func TestStartArguments(t *testing.T) {
	got := startArguments("/bin/wails3", "/work", viewgen.Location{Note: "a note", Moved: "/old"}, []string{"-mcp=127.0.0.1:1"})
	want := []string{constructorPackage, "-start", "-wails3", "/bin/wails3", "-folder", "/work", "-note", "a note", "-moved", "/old", "-mcp=127.0.0.1:1"}
	if !slices.Equal(got, want) {
		t.Fatalf("arguments = %q", got)
	}
	if got := startArguments("/bin/wails3", "/work", viewgen.Location{}, nil); slices.Contains(got, "-note") || slices.Contains(got, "-moved") {
		t.Fatalf("arguments = %q", got)
	}
}

func TestEditToolkitPointsAtThisCheckout(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	base := resolved(t, t.TempDir())
	writeProjectFiles(t, base, map[string]string{
		"toolkit/v3/go.mod":                      "module x\n",
		"toolkit/v3/internal/fluidui/gpu/doc.go": "package gpu\n",
		"project/go.mod":                         goMod("../gone/v3"),
		"project/views/home.view.json":           "{}",
	})
	t.Chdir(filepath.Join(base, "project"))
	if err := requireToolkit(); err == nil || !strings.Contains(err.Error(), "wails3 edit toolkit") {
		t.Fatalf("a moved project gave %v", err)
	}
	previous := debug.LocalModulePath
	debug.LocalModulePath = filepath.Join(base, "toolkit")
	t.Cleanup(func() { debug.LocalModulePath = previous })
	if err := pointAtToolkit(func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := requireToolkit(); err != nil {
		t.Fatalf("still moved: %v", err)
	}
}

func TestNewProjectBeginsAtThePath(t *testing.T) {
	base := resolved(t, t.TempDir())
	writeProjectFiles(t, base, map[string]string{
		"toolkit/v3/go.mod":                 "module x\n",
		"work/project/go.mod":               goMod("../../toolkit/v3"),
		"work/project/views/home.view.json": "{}",
		"work/project/views/deep/keep":      "",
		"work/empty/notes.txt":              "",
		"work/moved/go.mod":                 goMod("../../gone/v3"),
		"work/moved/views/home.view.json":   "{}",
	})
	work := filepath.Join(base, "work")
	t.Chdir(work)
	tests := []struct{ name, path, want string }{
		{"no path is here", "", work},
		{"a project that moved is beside it", "moved", work},
		{"a folder", "empty", filepath.Join(work, "empty")},
		{"a file is its folder", "empty/notes.txt", filepath.Join(work, "empty")},
		{"a project is beside it", "project", work},
		{"a view is beside its project", "project/views/home.view.json", work},
		{"deep in a project is beside it", "project/views/deep", work},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := newProjectFolder(tt.path)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
	if _, err := newProjectFolder("missing"); err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("a missing path gave %v", err)
	}
	// Run from inside a project, even one that has moved, and asked for nothing.
	for _, inside := range []string{"project/views", "moved"} {
		t.Chdir(filepath.Join(work, inside))
		if got, err := newProjectFolder(""); err != nil || got != work {
			t.Fatalf("from %s: %q, %v", inside, got, err)
		}
	}
}

func TestEditWithNoProjectPointsAtConstructor(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	t.Chdir(t.TempDir())
	err := Edit(&EditOptions{})
	if err == nil || !strings.Contains(err.Error(), "wails3 constructor") {
		t.Fatalf("err = %v", err)
	}
}

// Making a project needs the toolkit as Constructor does, and says so in the same words.
func TestInitFromANativeTemplateNeedsTheToolkit(t *testing.T) {
	previous := debug.LocalModulePath
	t.Cleanup(func() { debug.LocalModulePath = previous })
	// debug finds no checkout once it has moved, so it is the empty one that happens.
	for _, checkout := range []string{"", filepath.Join(t.TempDir(), "moved")} {
		debug.LocalModulePath = checkout
		t.Chdir(t.TempDir())
		_, want := checkToolkit(checkout, func(string) error { return nil })
		err := Init(&flags.Init{ProjectName: "hello", TemplateName: "fluid-starter", ProjectDir: ".", Quiet: true})
		if err == nil || want == nil || err.Error() != want.Error() {
			t.Fatalf("init said %v, and Constructor says %v", err, want)
		}
		if _, statErr := os.Stat("hello"); statErr == nil {
			t.Fatal("init left a project behind")
		}
	}
}

func TestConstructorSaysWhatIsMissingToCompile(t *testing.T) {
	none := func(string) (string, error) { return "", errors.New("not found") }
	some := func(name string) (string, error) { return "/usr/bin/" + name, nil }
	installed, missing := func() bool { return true }, func() bool { return false }

	for _, tc := range []struct {
		name  string
		goos  string
		look  func(string) (string, error)
		tools func() bool
		want  string
	}{
		{"a Mac with the tools", "darwin", some, installed, ""},
		{"a Mac with no compiler on PATH", "darwin", none, installed, "xcode-select --install"},
		{"a Mac with only Apple's stand-in cc", "darwin", some, missing, "xcode-select --install"},
		{"Linux, which needs none", "linux", none, missing, ""},
		{"Windows, which needs none", "windows", none, missing, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := checkConstructorCompiler(tc.goos, tc.look, tc.tools)
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("said %v", err)
			}
			if strings.Contains(err.Error(), "\n") {
				t.Fatalf("more than a sentence: %v", err)
			}
		})
	}
}

// TestConstructorCompilesWithCOnlyOnMacOS: Linux builds it with purego, so it needs no C
// compiler, no GTK or WebKitGTK development files, and no WebKitGTK to run.
func TestConstructorCompilesWithCOnlyOnMacOS(t *testing.T) {
	if constructorCgo("windows") != "CGO_ENABLED=0" || constructorCgo("darwin") != "CGO_ENABLED=1" || constructorCgo("linux") != "CGO_ENABLED=0" {
		t.Fatal(constructorCgo("windows"), constructorCgo("darwin"), constructorCgo("linux"))
	}
	if got := strings.Join(constructorTags("linux"), " "); got != "-tags purego" {
		t.Fatalf("linux tags: %q", got)
	}
	if constructorTags("darwin") != nil || constructorTags("windows") != nil {
		t.Fatal("only Linux names purego")
	}
}

func TestConstructorTargetsOneMacOS(t *testing.T) {
	joined := strings.Join(constructorBuild("darwin"), " ")
	for _, want := range []string{"CGO_ENABLED=1", "CGO_CFLAGS=-mmacosx-version-min=13.0", "CGO_LDFLAGS=-mmacosx-version-min=13.0", "MACOSX_DEPLOYMENT_TARGET=13.0"} {
		if !strings.Contains(joined, want) {
			t.Errorf("darwin has no %s: %s", want, joined)
		}
	}
	if got := strings.Join(constructorBuild("windows"), " "); got != "CGO_ENABLED=0" {
		t.Errorf("windows: %s", got)
	}
	if toolTarget("linux") != nil || toolTarget("windows") != nil {
		t.Error("only macOS has a target to name")
	}
}
