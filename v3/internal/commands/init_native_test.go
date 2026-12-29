package commands

import (
	"bytes"
	"encoding/json"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
)

// cleanGit makes Git behave as on a machine that has never been configured.
func cleanGit(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
}

func initNative(t *testing.T, directory string, change func(*flags.Init)) string {
	t.Helper()
	t.Setenv(features.FluidUIEnv, "1")
	working, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(working) })
	options := &flags.Init{TemplateName: "views-blank", ProjectName: "hello", ProjectDir: directory, ModulePath: "hello", SkipGoModTidy: true, Quiet: true, ProductName: defaultProductName}
	if change != nil {
		change(options)
	}
	if err := Init(options); err != nil {
		t.Fatal(err)
	}
	return options.ProjectDir
}

func TestPlainInitMentionsTheGPUTemplate(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	plain := &flags.Init{TemplateName: "vanilla", ProjectName: "hello"}
	if line := gpuTemplateHint(plain); !strings.Contains(line, "-t fluid-starter") {
		t.Fatalf("plain init says %q", line)
	}
	for name, options := range map[string]*flags.Init{
		"a chosen template": {TemplateName: "react", ProjectName: "hello"},
		"the GPU template":  {TemplateName: "fluid-starter", ProjectName: "hello"},
		"quiet":             {TemplateName: "vanilla", ProjectName: "hello", Quiet: true},
	} {
		if line := gpuTemplateHint(options); line != "" {
			t.Errorf("%s: says %q", name, line)
		}
	}
}

func gitOutput(t *testing.T, directory string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", directory}, args...)...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
	return strings.TrimSpace(string(output))
}

func TestNativeInitCommitsOnACleanMachine(t *testing.T) {
	cleanGit(t)
	project := initNative(t, t.TempDir(), nil)
	if got := gitOutput(t, project, "rev-list", "--count", "HEAD"); got != "1" {
		t.Fatalf("commits = %s", got)
	}
	if got := gitOutput(t, project, "status", "--porcelain"); got != "" {
		t.Fatalf("the first commit left things out:\n%s", got)
	}
	if got := gitOutput(t, project, "log", "-1", "--format=%an <%ae>"); got != "Wails <wails@localhost>" {
		t.Fatalf("author = %s", got)
	}
	if got := gitOutput(t, project, "ls-files", ".gitignore", "views/home.view.json"); !strings.Contains(got, ".gitignore") {
		t.Fatalf("tracked: %s", got)
	}
}

func TestNativeInitKeepsTheUsersIdentity(t *testing.T) {
	cleanGit(t)
	config := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(config, []byte("[user]\n\tname = Ada\n\temail = ada@example.com\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", config)
	project := initNative(t, t.TempDir(), nil)
	if got := gitOutput(t, project, "log", "-1", "--format=%an <%ae>"); got != "Ada <ada@example.com>" {
		t.Fatalf("author = %s", got)
	}
}

func TestNativeInitWithNoGit(t *testing.T) {
	cleanGit(t)
	project := initNative(t, t.TempDir(), func(options *flags.Init) { options.NoGit = true })
	if _, err := os.Stat(filepath.Join(project, ".git")); !os.IsNotExist(err) {
		t.Fatalf("--no-git made a repository: %v", err)
	}
}

func TestNativeInitWithoutGitStillCreatesTheProject(t *testing.T) {
	cleanGit(t)
	t.Setenv("PATH", t.TempDir())
	project := initNative(t, t.TempDir(), nil)
	if _, err := os.Stat(filepath.Join(project, "views", "home.view.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(project, ".git")); !os.IsNotExist(err) {
		t.Fatalf(".git: %v", err)
	}
}

func TestNativeInitJoinsAnExistingRepository(t *testing.T) {
	cleanGit(t)
	parent := t.TempDir()
	gitOutput(t, parent, "init", "--quiet")
	project := initNative(t, parent, nil)
	if _, err := os.Stat(filepath.Join(project, ".git")); !os.IsNotExist(err) {
		t.Fatalf("made a repository inside a repository: %v", err)
	}
}

func TestWebInitStaysOutOfGit(t *testing.T) {
	cleanGit(t)
	project := initNative(t, t.TempDir(), func(options *flags.Init) { options.TemplateName = "vanilla" })
	if _, err := os.Stat(filepath.Join(project, ".git")); !os.IsNotExist(err) {
		t.Fatalf(".git: %v", err)
	}
}

func TestNativeInitUsesLookAndModule(t *testing.T) {
	cleanGit(t)
	project := initNative(t, t.TempDir(), func(options *flags.Init) {
		options.Look = "australis"
		options.ModulePath = "example.com/hello"
	})
	view, err := os.ReadFile(filepath.Join(project, "views", "home.view.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(view), `"family": "australis"`) {
		t.Fatalf("view:\n%s", view)
	}
	if !strings.Contains(string(view), `"title": "`+filepath.Base(project)+`"`) {
		t.Fatalf("the window is not named after the project:\n%s", view)
	}
	module, err := os.ReadFile(filepath.Join(project, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	// A Windows checkout with core.autocrlf gives the templates CRLF line endings.
	if !strings.HasPrefix(strings.ReplaceAll(string(module), "\r\n", "\n"), "module example.com/hello\n") {
		t.Fatalf("go.mod:\n%s", module)
	}
}

func TestNewProjectNamesItsLinuxPackageSensibly(t *testing.T) {
	read := func(t *testing.T, project string) string {
		t.Helper()
		loaded, err := manifest.Load(project, "")
		if err != nil {
			t.Fatal(err)
		}
		linux := loaded.Config.Package.Linux
		if linux.Deb.Maintainer != linux.RPM.Maintainer || linux.Deb.Maintainer != linux.ArchLinux.Maintainer {
			t.Fatalf("the Linux packages disagree: %+v", linux)
		}
		return linux.Deb.Maintainer
	}
	t.Run("with no Git identity", func(t *testing.T) {
		cleanGit(t)
		maintainer := read(t, initNative(t, t.TempDir(), func(options *flags.Init) { options.ProductCompany = "My Company" }))
		if maintainer != "My Company <noreply@example.com>" {
			t.Fatalf("maintainer: %q", maintainer)
		}
	})
	t.Run("with a Git identity", func(t *testing.T) {
		cleanGit(t)
		home := t.TempDir()
		config := filepath.Join(home, "gitconfig")
		if err := os.WriteFile(config, []byte("[user]\n\tname = Ada Lovelace\n\temail = ada@example.org\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Setenv("GIT_CONFIG_GLOBAL", config)
		if maintainer := read(t, initNative(t, t.TempDir(), nil)); maintainer != "Ada Lovelace <ada@example.org>" {
			t.Fatalf("maintainer: %q", maintainer)
		}
	})
}

func TestGoTemplateIsOneFileWithTheUsualSetup(t *testing.T) {
	cleanGit(t)
	project := initNative(t, t.TempDir(), func(options *flags.Init) { options.TemplateName = "fluid-starter" })
	if _, err := os.Stat(filepath.Join(project, "views")); !os.IsNotExist(err) {
		t.Fatalf("a Go project has no views: %v", err)
	}
	for _, name := range []string{"main.go", "go.mod", "AGENTS.md", "README.md", ".gitignore", "wails.yaml", "build/appicon.png"} {
		if _, err := os.Stat(filepath.Join(project, name)); err != nil {
			t.Error(err)
		}
	}
	for name, want := range map[string]string{"AGENTS.md": "wails3 shot", "README.md": "main.go"} {
		data, err := os.ReadFile(filepath.Join(project, name))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), want) || strings.Contains(string(data), "views/home") {
			t.Errorf("%s is the views project's, or says nothing of %s", name, want)
		}
	}
	t.Chdir(project)
	if !nativeProject(defaultConfig) {
		t.Error("the project should be native, or wails3 dev would look for a frontend")
	}
	// A project written in Go has no views for this to do, and it must say so quietly.
	if err := EditSync(&EditSyncOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("views"); !os.IsNotExist(err) {
		t.Fatalf("sync made views: %v", err)
	}
}

func TestGoTemplateTakesALook(t *testing.T) {
	cleanGit(t)
	read := func(look string) string {
		project := initNative(t, t.TempDir(), func(options *flags.Init) {
			options.TemplateName, options.Look, options.NoGit = "fluid-starter", look, true
		})
		data, err := os.ReadFile(filepath.Join(project, "main.go"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "main.go", data, 0); err != nil {
			t.Fatalf("%v\n%s", err, data)
		}
		return string(data)
	}
	if got := read(""); strings.Contains(got, "skins") {
		t.Fatalf("the default look needs no skin:\n%s", got)
	}
	if got := read("australis"); !strings.Contains(got, "window.Skin(skins.Australis)") || !strings.Contains(got, `pkg/fluidui/skins"`) {
		t.Fatalf("main.go:\n%s", got)
	}
}

func TestPlainInitMakesAWebProject(t *testing.T) {
	field, ok := reflect.TypeOf(flags.Init{}).FieldByName("TemplateName")
	if !ok || field.Tag.Get("default") != "vanilla" {
		t.Fatalf("wails3 init with no -t must make vanilla, as upstream does: %q", field.Tag)
	}
}

func TestGoTemplateNamesItsModuleFromTheProject(t *testing.T) {
	cleanGit(t)
	saved := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", saved)
	project := initNative(t, t.TempDir(), func(options *flags.Init) {
		options.TemplateName, options.ModulePath, options.ProjectName, options.NoGit = "fluid-starter", "", "Notes App", true
	})
	module, err := os.ReadFile(filepath.Join(project, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(strings.ReplaceAll(string(module), "\r\n", "\n"), "module notes-app\n") {
		t.Fatalf("go.mod:\n%s", module)
	}
	if _, err := os.Stat(filepath.Join(project, "main.go")); err != nil {
		t.Fatal(err)
	}
}

func TestGoProjectExplainsTheViewCommands(t *testing.T) {
	cleanGit(t)
	project := initNative(t, t.TempDir(), func(options *flags.Init) { options.TemplateName, options.NoGit = "fluid-starter", true })
	t.Chdir(project)
	for name, run := range map[string]func() error{
		"check": func() error { return requireProject() },
		"open":  func() error { _, err := selectView(""); return err },
	} {
		if err := run(); err == nil || !strings.Contains(err.Error(), "written in Go") {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := EditNewView("home"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"views/home.view.json", "views/home.go", "views/views_gen.go", "views/components/.gitkeep"} {
		if _, err := os.Stat(name); err != nil {
			t.Error(err)
		}
	}
}

func TestEditSyncStillAsksForAProjectElsewhere(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := EditSync(&EditSyncOptions{}); err == nil || !strings.Contains(err.Error(), "no ./views folder") {
		t.Fatalf("err = %v", err)
	}
}

func TestInitRefusesAModuleGoWouldRefuseBeforeWritingAnything(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	directory := t.TempDir()
	options := &flags.Init{TemplateName: "views-blank", ProjectName: "go", ProjectDir: directory, ModulePath: "go", SkipGoModTidy: true, Quiet: true, ProductName: defaultProductName}
	if err := Init(options); err == nil || !strings.Contains(err.Error(), "Go keeps the name") {
		t.Fatalf("err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(directory, "go")); !os.IsNotExist(err) {
		t.Fatalf("something was written: %v", err)
	}
}

// This used to end in a panic and a goroutine stack, which a dialog then showed.
func TestInitExplainsAFolderItCannotUse(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads everything")
	}
	if runtime.GOOS == "windows" {
		t.Skip("Windows keeps access in ACLs, so mode bits cannot lock a folder")
	}
	t.Setenv(features.FluidUIEnv, "1")
	for name, mode := range map[string]os.FileMode{"unreadable": 0, "read only": 0o555} {
		t.Run(name, func(t *testing.T) {
			t.Chdir(".") // init moves into a project it made; the next test starts here
			directory := t.TempDir()
			if err := os.Chmod(directory, mode); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(directory, 0o755) })
			options := &flags.Init{TemplateName: "views-blank", ProjectName: "hello", ProjectDir: directory, ModulePath: "hello", SkipGoModTidy: true, Quiet: true, ProductName: defaultProductName}
			err := Init(options)
			if err == nil || !strings.HasPrefix(err.Error(), "you do not have permission to use ") || !strings.Contains(err.Error(), directory) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestLocalNativeTemplateGetsTheSharedFiles(t *testing.T) {
	cleanGit(t)
	template := filepath.Join(t.TempDir(), "starter")
	files := map[string]string{
		"template.yaml":        "name: Starter\nshortname: starter\nauthor: Me\ndescription: Mine\nversion: v0.0.1\nwailsVersion: 3\nnative: true\n",
		"main.go.tmpl":         "package main\n\nfunc main() {}\n",
		"README.md.tmpl":       "# Mine\n",
		"views/home.view.json": `{"version": 1, "theme": {"family": "borealis"}}`,
	}
	for name, content := range files {
		path := filepath.Join(template, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	project := initNative(t, t.TempDir(), func(options *flags.Init) { options.TemplateName = template })
	for _, name := range []string{"go.mod", "wails.yaml", ".gitignore", "AGENTS.md", "main.go", "views/home.view.json"} {
		if _, err := os.Stat(filepath.Join(project, name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	readme, err := os.ReadFile(filepath.Join(project, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(readme) != "# Mine\n" {
		t.Fatalf("the template's README lost to the shared one:\n%s", readme)
	}
	if _, err := os.Stat(filepath.Join(project, "template.yaml")); !os.IsNotExist(err) {
		t.Fatalf("template.yaml left behind: %v", err)
	}
}

func TestInitListsTemplatesAsJSON(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	var output bytes.Buffer
	if err := printTemplatesJSON(&output); err != nil {
		t.Fatal(err)
	}
	var listed []templateListing
	if err := json.Unmarshal(output.Bytes(), &listed); err != nil {
		t.Fatalf("%v\n%s", err, output.String())
	}
	found := map[string]templateListing{}
	for _, template := range listed {
		found[template.Name] = template
	}
	blank := found["views-blank"]
	if blank.Title != "Blank" || !blank.Native || blank.Preview != "views/home.view.json" || blank.Description == "" {
		t.Fatalf("views-blank = %+v", blank)
	}
	if found["fluid-starter"].Title != "Blank Go" || !found["fluid-starter"].Native {
		t.Fatalf("fluid-starter = %+v", found["fluid-starter"])
	}
	if found["fluid-views"].Title != "Settings" {
		t.Fatalf("fluid-views = %+v", found["fluid-views"])
	}
	if web, ok := found["vanilla"]; !ok || web.Native {
		t.Fatalf("vanilla = %+v", web)
	}
}
