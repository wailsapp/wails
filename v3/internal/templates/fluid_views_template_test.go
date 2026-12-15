package templates

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"text/template"

	"github.com/wailsapp/wails/v3/internal/debug"
	"github.com/wailsapp/wails/v3/internal/devrun"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"gopkg.in/yaml.v3"
)

const fluidViewsTemplate = "fluid-views"

func nativeTemplates(t *testing.T) []TemplateData {
	t.Helper()
	t.Setenv(features.FluidUIEnv, "1")
	var native []TemplateData
	for _, template := range GetDefaultTemplates() {
		if template.Native {
			native = append(native, template)
		}
	}
	if len(native) < 2 {
		t.Fatalf("native templates = %d, want fluid-views and views-blank", len(native))
	}
	return native
}

func TestNativeTemplatesFollowTheFlag(t *testing.T) {
	listed := func() (names []string) {
		for _, template := range GetDefaultTemplates() {
			if template.Native {
				names = append(names, template.Name)
			}
		}
		return names
	}
	t.Setenv(features.FluidUIEnv, "1")
	if len(listed()) < 2 {
		t.Fatal("templates are hidden with the flag on")
	}
	t.Setenv(features.FluidUIEnv, "0")
	if names := listed(); len(names) != 0 {
		t.Fatalf("%v listed with the flag off", names)
	}
}

func TestNativeTemplatesUseOnlyPublicPackages(t *testing.T) {
	roots := []string{"_views"}
	for _, native := range nativeTemplates(t) {
		roots = append(roots, native.Name)
	}
	for _, root := range roots {
		err := fs.WalkDir(templates, root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			data, err := fs.ReadFile(templates, path)
			if err != nil {
				return err
			}
			// A plain _test.go is the repository's test of the template, which a project
			// does not get (see projectFiles), so it may use the repository's internals.
			shipped := !repositoryTest(path)
			if shipped && (strings.Contains(string(data), "/internal/fluidui\"") || strings.Contains(string(data), "wails/v3/internal/") || strings.Contains(string(data), "asmr")) {
				t.Errorf("%s reaches past the public API", path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// A template's Go is not compiled until a project is, so check here that each file
// imports the package of every name it uses.
// The README says a window follows the system, so every view a new project starts
// with has to ask for that.
func TestNewViewsFollowTheSystem(t *testing.T) {
	found := 0
	err := fs.WalkDir(templates, ".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(file, ".view.json") {
			return err
		}
		data, err := fs.ReadFile(templates, file)
		if err != nil {
			return err
		}
		found++
		if !regexp.MustCompile(`"theme":\s*\{[^}]*"mode":\s*"system"`).Match(data) {
			t.Errorf("%s does not follow the system", file)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found < 3 {
		t.Fatalf("checked %d views", found)
	}
}

func TestNativeTemplatesImportWhatTheyUse(t *testing.T) {
	packages := map[string]string{"ui": "github.com/wailsapp/wails/v3/pkg/fluidui", "view": "github.com/wailsapp/wails/v3/pkg/fluidui/view"}
	for _, native := range nativeTemplates(t) {
		err := fs.WalkDir(templates, native.Name, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go.tmpl") {
				return err
			}
			data, err := fs.ReadFile(templates, path)
			if err != nil {
				return err
			}
			var code strings.Builder
			for line := range strings.SplitSeq(string(data), "\n") {
				if !strings.HasPrefix(strings.TrimSpace(line), "//") {
					code.WriteString(line + "\n")
				}
			}
			for _, file := range regexp.MustCompile(`"([\w-]+\.view\.json)"`).FindAllStringSubmatch(code.String(), -1) {
				if _, err := fs.Stat(templates, native.Name+"/views/"+file[1]); err != nil {
					t.Errorf("%s opens %s, which the template lacks", path, file[1])
				}
			}
			for name, importPath := range packages {
				used := regexp.MustCompile(`\b` + name + `\.[A-Z]`).MatchString(code.String())
				if used && !strings.Contains(code.String(), strconv.Quote(importPath)) {
					t.Errorf("%s uses %s without importing it", path, name)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// A wails3 installed from a release makes FluidUI projects that require the release,
// like any Go dependency; one built from a checkout points them at the checkout.
func TestNativeTemplatesBuildAgainstTheReleaseOrTheCheckout(t *testing.T) {
	previous := debug.LocalModulePath
	t.Cleanup(func() { debug.LocalModulePath = previous })
	debug.LocalModulePath = ""
	native := &Template{Native: true}
	if err := checkNativeOptions(native, &flags.Init{TemplateName: "local"}, ""); err != nil {
		t.Fatalf("a release makes FluidUI projects: %v", err)
	}
	source, err := templates.ReadFile("_views/go.mod.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	render := func(local string) string {
		var out strings.Builder
		parsed := template.Must(template.New("go.mod").Parse(string(source)))
		if err := parsed.Execute(&out, TemplateOptions{Init: &flags.Init{}, LocalModulePath: local, WailsVersion: "v3.9.9"}); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	if released := render(""); strings.Contains(released, "replace") || !strings.Contains(released, "require github.com/wailsapp/wails/v3 v3.9.9") {
		t.Fatalf("a release's project:\n%s", released)
	}
	if local := render("../../wails/"); !strings.Contains(local, `replace github.com/wailsapp/wails/v3 => "../../wails/v3"`) {
		t.Fatalf("a checkout's project:\n%s", local)
	}
}

func TestNativeTemplatesRespectTheFlagByKindNotName(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "0")
	err := checkNativeOptions(&Template{Native: true}, &flags.Init{TemplateName: "local"}, "../")
	if err == nil || !strings.Contains(err.Error(), features.FluidUIEnv) {
		t.Fatalf("err = %v", err)
	}
}

func TestLooksMustBeKnown(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	if err := checkNativeOptions(&Template{Native: true}, &flags.Init{Look: "australis"}, "../"); err != nil {
		t.Fatal(err)
	}
	if err := checkNativeOptions(&Template{Native: true}, &flags.Init{Look: "paper"}, "../"); err == nil {
		t.Fatal("accepted an unknown look")
	}
	if err := checkNativeOptions(&Template{}, &flags.Init{Look: "australis"}, ""); err == nil {
		t.Fatal("a web template has no look")
	}
}

func TestStartScreenFieldsAreFilledIn(t *testing.T) {
	for _, native := range nativeTemplates(t) {
		if native.Title == "" || native.Description == "" {
			t.Errorf("%s has no title or description: %+v", native.Name, native)
		}
		if _, err := fs.Stat(templates, path.Join(native.Name, native.Preview)); err != nil {
			t.Errorf("%s preview: %v", native.Name, err)
		}
	}
}

// Generated files are stored rendered, so nothing may drift from what wails3 edit
// sync would write for the project.
func TestNativeTemplatesCarryCurrentGeneratedFiles(t *testing.T) {
	for _, native := range nativeTemplates(t) {
		t.Run(native.Name, func(t *testing.T) {
			directory := t.TempDir()
			folder := native.Name + "/views"
			if _, err := fs.Stat(templates, folder); errors.Is(err, fs.ErrNotExist) {
				t.Skip("a template written in Go has nothing generated")
			}
			err := fs.WalkDir(templates, folder, func(file string, entry fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				relative := strings.TrimPrefix(strings.TrimPrefix(file, folder), "/")
				if entry.IsDir() {
					return os.MkdirAll(filepath.Join(directory, filepath.FromSlash(relative)), 0o755)
				}
				data, err := fs.ReadFile(templates, file)
				if err != nil {
					return err
				}
				name := strings.TrimSuffix(relative, ".tmpl")
				if strings.HasSuffix(relative, ".tmpl") {
					parsed, err := template.New(path.Base(name)).Parse(string(data))
					if err != nil {
						return err
					}
					var rendered bytes.Buffer
					if err := parsed.Execute(&rendered, map[string]string{"BinaryName": "hello"}); err != nil {
						return err
					}
					data = rendered.Bytes()
				}
				return os.WriteFile(filepath.Join(directory, filepath.FromSlash(name)), data, 0o644)
			})
			if err != nil {
				t.Fatal(err)
			}
			written, err := viewgen.Sync(directory)
			if err != nil {
				t.Fatal(err)
			}
			if len(written) != 0 {
				t.Fatalf("regenerating changed %v, so the template's copies are stale", written)
			}
			source, err := os.ReadFile(filepath.Join(directory, viewgen.GeneratedFile))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(string(source), "// Cynhyrchwyd y ffeil hon yn awtomatig.") {
				t.Fatalf("the Welsh line is not first:\n%s", source)
			}
		})
	}
}

func TestViewsTaskfileRendersForTask(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "fluidui", "constructor", "testdata", "legacy-views-Taskfile.tmpl.yml"))
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := template.New("Taskfile").Parse(string(source))
	if err != nil {
		t.Fatal(err)
	}
	var rendered bytes.Buffer
	if err = parsed.Execute(&rendered, map[string]string{"BinaryName": "hello"}); err != nil {
		t.Fatal(err)
	}
	var taskfile struct {
		Includes map[string]string `yaml:"includes"`
		Vars     map[string]string `yaml:"vars"`
		Env      map[string]string `yaml:"env"`
		Tasks    map[string]any    `yaml:"tasks"`
	}
	if err = yaml.Unmarshal(rendered.Bytes(), &taskfile); err != nil {
		t.Fatalf("%v\n%s", err, rendered.Bytes())
	}
	// Without these every object file in a macOS build gets a linker warning.
	if !strings.Contains(taskfile.Env["MACOSX_DEPLOYMENT_TARGET"], "13.0") || !strings.Contains(taskfile.Env["CGO_CFLAGS"], "-mmacosx-version-min=13.0") || !strings.Contains(taskfile.Env["CGO_LDFLAGS"], "-mmacosx-version-min=13.0") {
		t.Errorf("no macOS target for the dev build: %v", taskfile.Env)
	}
	for _, name := range []string{"common", "darwin", "linux", "windows"} {
		if taskfile.Includes[name] == "" {
			t.Errorf("Taskfile does not include %s", name)
		}
	}
	for _, name := range []string{"build", "package", "package:darwin", "package:linux", "package:windows"} {
		if _, ok := taskfile.Tasks[name]; !ok {
			t.Errorf("Taskfile has no %s task", name)
		}
	}
	// What wails3 package last says is what it made, so it follows the AppImage.
	task := string(rendered.Bytes())
	if strings.Index(task, "package:linux:appimage:{{if") > strings.Index(task, "Packaged {{.APP_NAME}} in") {
		t.Error("the Linux package summary does not account for the AppImage")
	}
	// wails3 dev compiles before it runs this. Compiling here too would overlap the build
	// a second save starts, and starting a program that is being written fails on Windows.
	run, _ := taskfile.Tasks["run"].(map[string]any)
	if _, compiles := run["deps"]; compiles || !strings.Contains(task, "'{{if ."+devrun.WindowStateEnv+"}}prepared{{else}}prepare{{end}}'") {
		t.Errorf("run compiles under wails3 dev: %v", run)
	}
	if taskfile.Vars["APP_NAME"] != "hello" || taskfile.Vars["GOOS"] != "{{.GOOS | default OS}}" {
		t.Errorf("vars were not rendered for Task: %v", taskfile.Vars)
	}
}

func TestApplyLookChangesOnlyTheFamily(t *testing.T) {
	directory := t.TempDir()
	if err := os.Mkdir(filepath.Join(directory, "views"), 0o755); err != nil {
		t.Fatal(err)
	}
	view := filepath.Join(directory, "views", "home.view.json")
	if err := os.WriteFile(view, []byte(`{"name": "x", "theme": { "family": "borealis", "mode": "light" }}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := applyLook(directory, "australis"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(view)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"name": "x", "theme": { "family": "australis", "mode": "light" }}` {
		t.Fatalf("view = %s", data)
	}
}

// Every Go template is a Go project, so an agent gets the same guide in each. What is
// particular to a layout goes in its README, which the guide sends the agent to.
func TestGoTemplatesKeepTheGoGuide(t *testing.T) {
	blank, err := templates.ReadFile("fluid-starter/AGENTS.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"fluid-motion", "fluid-sidebar", "fluid-tray", "fluid-navbar", "fluid-list-detail", "fluid-wizard", "fluid-launcher"} {
		guide, err := templates.ReadFile(name + "/AGENTS.md")
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(blank, guide) {
			t.Errorf("%s/AGENTS.md and fluid-starter/AGENTS.md have drifted", name)
		}
	}
}

// An example says what to look at and shows what it looks like.
func TestExamplesComeWithAReadmeAndAPicture(t *testing.T) {
	found := 0
	for _, native := range nativeTemplates(t) {
		if !native.Example {
			continue
		}
		found++
		for _, file := range []string{"README.md.tmpl", "docs/preview.png"} {
			if _, err := fs.Stat(templates, path.Join(native.Name, file)); err != nil {
				t.Errorf("%s: %v", native.Name, err)
			}
		}
	}
	if found < 6 {
		t.Fatalf("%d examples", found)
	}
}

// A name that is no built-in template is a remote or local one, not a crash.
func TestAnUnknownTemplateIsNotNative(t *testing.T) {
	if IsNative("no-such-template") {
		t.Fatal("an unknown template is native")
	}
}

// TestRetiredTemplateNamesStillResolve keeps `wails3 init -t aurora-views` working
// after the template became fluid-views.
func TestRetiredTemplateNamesStillResolve(t *testing.T) {
	if got := CanonicalName("aurora-views"); got != fluidViewsTemplate {
		t.Fatalf("CanonicalName(aurora-views) = %q", got)
	}
	if got := CanonicalName("vanilla"); got != "vanilla" {
		t.Fatalf("CanonicalName(vanilla) = %q", got)
	}
	if !ValidTemplateName("aurora-views") || !IsNative("aurora-views") {
		t.Fatal("the old name is not accepted as the new template")
	}
}
