package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
)

func TestProjectDirectoryIsTheParentOfViews(t *testing.T) {
	root := t.TempDir()
	project, err := projectDirectory(filepath.Join(root, "views", "notes.view.json"))
	if err != nil || project != root {
		t.Fatalf("project = %q, err = %v", project, err)
	}
	if _, err := projectDirectory(filepath.Join(root, "notes.view.json")); err == nil {
		t.Fatal("a view outside views/ has no project")
	}
}

func TestReasonIsTheLastThingSaid(t *testing.T) {
	failed := errors.New("exit status 1")
	for _, tc := range []struct {
		stderr, stdout, want string
	}{
		{"log line\nNotes already has an action Save\n", "", "Notes already has an action Save"},
		{"", "usage: wails3 edit add\n", "usage: wails3 edit add"},
		{"  \n", "", "exit status 1"},
	} {
		if got := reason([]byte(tc.stderr), []byte(tc.stdout), failed); got.Error() != tc.want {
			t.Errorf("reason = %q, want %q", got, tc.want)
		}
	}
}

func TestEditorCommandPrefersOneThatGoesToALine(t *testing.T) {
	location := constructor.SourceLocation{File: "/p/views/notes.go", Line: 12}
	find := func(installed ...string) func(string) (string, error) {
		return func(name string) (string, error) {
			for _, candidate := range installed {
				if candidate == name {
					return "/bin/" + name, nil
				}
			}
			return "", errors.New("not found")
		}
	}
	for _, tc := range []struct {
		installed []string
		system    string
		want      string
	}{
		{[]string{"code", "zed"}, "darwin", "/bin/code --goto /p/views/notes.go:12"},
		{[]string{"zed"}, "darwin", "/bin/zed /p/views/notes.go:12"},
		{[]string{"goland"}, "linux", "/bin/goland --line 12 /p/views/notes.go"},
		{nil, "darwin", "open -t /p/views/notes.go"},
		{nil, "linux", "xdg-open /p/views/notes.go"},
	} {
		cmd := editorCommand(location, find(tc.installed...), tc.system)
		args := append([]string{}, cmd.Args...)
		if tc.installed != nil {
			args[0] = cmd.Path
		}
		if got := strings.Join(args, " "); got != tc.want {
			t.Errorf("%v on %s: %q", tc.installed, tc.system, got)
		}
	}
}

func TestBuildErrorsKeepsTheCompilersLines(t *testing.T) {
	output := "# example/views\nld: warning: ignored\nviews/notes.go:3:2: undefined: x\nviews/notes.go:4:2: undefined: y\nviews/notes.go:5:2: undefined: z\nviews/notes.go:6:2: undefined: w\n"
	want := "views/notes.go:3:2: undefined: x · views/notes.go:4:2: undefined: y · views/notes.go:5:2: undefined: z"
	if got := buildErrors(output); got != want {
		t.Fatalf("got %q", got)
	}
}

func TestBuildErrorsHaveNoControlCharacters(t *testing.T) {
	output := "error obtaining VCS status: exit status 128\n\tUse -buildvcs=false to disable VCS stamping.\n"
	want := "error obtaining VCS status: exit status 128 · Use -buildvcs=false to disable VCS stamping."
	if got := buildErrors(output); got != want {
		t.Fatalf("got %q", got)
	}
}

// fakeWails puts a script on PATH that records its arguments and stdin.
func fakeWails(t *testing.T, script string) (view, record string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script")
	}
	bin := t.TempDir()
	root := t.TempDir()
	record = filepath.Join(root, "record")
	path := filepath.Join(bin, "wails3")
	body := "#!/bin/sh\necho \"$PWD|$*\" > " + record + "\ncat >> " + record + "\n" + script
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := os.Mkdir(filepath.Join(root, "views"), 0o755); err != nil {
		t.Fatal(err)
	}
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(real, "views", "notes.view.json"), record
}

func recorded(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestGoCodeRunsTheCLIFromTheProject(t *testing.T) {
	view, record := fakeWails(t, "exit 0\n")
	project := filepath.Dir(filepath.Dir(view))
	if err := (goCode{}).AddProperty(view, "notes.Title", "[]string"); err != nil {
		t.Fatal(err)
	}
	if got, want := recorded(t, record), project+"|edit add property notes.Title []string\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if err := (goCode{}).AddAction(view, "notes.Save", ""); err != nil {
		t.Fatal(err)
	}
	if got, want := recorded(t, record), project+"|edit add action notes.Save\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if err := (goCode{}).RemoveProperty(view, "notes.Title", "[]string"); err != nil {
		t.Fatal(err)
	}
	if got, want := recorded(t, record), project+"|edit remove property --type []string notes.Title\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if err := (goCode{}).RemoveAction(view, "notes.Save"); err != nil {
		t.Fatal(err)
	}
	if got, want := recorded(t, record), project+"|edit remove action notes.Save\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestGoCodeReadsAndWritesFiles(t *testing.T) {
	view, record := fakeWails(t, `echo '{"file":"views/notes.go","line":7,"source":"package","hash":"abc","problem":"views/notes.go:1:8: expected name"}'`+"\n")
	project := filepath.Dir(filepath.Dir(view))
	file, err := (goCode{}).ReadFile(view, "notes.save")
	if err != nil {
		t.Fatal(err)
	}
	if file.File != filepath.Join(project, "views", "notes.go") || file.Line != 7 || file.Hash != "abc" || file.Problem == "" {
		t.Fatalf("file = %+v", file)
	}
	if got, want := recorded(t, record), project+"|edit code get-file notes.save\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if _, err := (goCode{}).WriteFile(view, "notes", "the source", "abc"); err != nil {
		t.Fatal(err)
	}
	if got, want := recorded(t, record), project+"|edit code set-file --hash abc notes\nthe source"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestAFailedLauncherIsNoSuccess(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses Unix commands")
	}
	if err := launch(exec.Command("false")); err == nil {
		t.Fatal("a launcher that failed read as opened")
	}
	if err := launch(exec.Command("true")); err != nil {
		t.Fatal(err)
	}
	if err := launch(exec.Command("/no/such/launcher")); err == nil {
		t.Fatal("a missing launcher read as opened")
	}
}

func TestEditorCommandsFallBackToTheEnvironment(t *testing.T) {
	location := constructor.SourceLocation{File: "/p/views/notes.go", Line: 12}
	find := func(installed ...string) func(string) (string, error) {
		return func(name string) (string, error) {
			if slices.Contains(installed, name) {
				return "/bin/" + name, nil
			}
			return "", errors.New("not found")
		}
	}
	environment := func(visual, editor string) func(string) string {
		return func(name string) string {
			return map[string]string{"VISUAL": visual, "EDITOR": editor}[name]
		}
	}
	for _, tc := range []struct {
		name           string
		find           func(string) (string, error)
		visual, editor string
		want           []string
	}{
		{"nothing set", find(), "", "", []string{"xdg-open /p/views/notes.go"}},
		{"both set", find("gedit", "kate"), "gedit", "kate --new", []string{"xdg-open /p/views/notes.go", "/bin/gedit /p/views/notes.go", "/bin/kate --new /p/views/notes.go"}},
		{"a terminal editor would sit unseen", find("vim", "nano"), "vim", "nano", []string{"xdg-open /p/views/notes.go"}},
		{"a name not installed", find(), "gedit", "", []string{"xdg-open /p/views/notes.go"}},
		{"a line-aware editor comes first", find("code", "gedit"), "gedit", "", []string{"/bin/code --goto /p/views/notes.go:12", "xdg-open /p/views/notes.go", "/bin/gedit /p/views/notes.go"}},
	} {
		var got []string
		for _, cmd := range editorCommands(location, tc.find, environment(tc.visual, tc.editor), "linux") {
			args := slices.Clone(cmd.Args)
			if strings.HasPrefix(cmd.Path, "/bin/code") {
				args[0] = cmd.Path
			}
			got = append(got, strings.Join(args, " "))
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q", tc.name, got)
		}
	}
}

func TestGoCodeReadsAndWritesMethods(t *testing.T) {
	view, record := fakeWails(t, `echo '{"file":"views/notes.go","line":7,"source":"func x","hash":"abc"}'`+"\n")
	project := filepath.Dir(filepath.Dir(view))
	method, err := (goCode{}).ReadMethod(view, "notes.save")
	if err != nil {
		t.Fatal(err)
	}
	if method.File != filepath.Join(project, "views", "notes.go") || method.Line != 7 || method.Hash != "abc" || method.Source != "func x" {
		t.Fatalf("method = %+v", method)
	}
	if _, err := (goCode{}).WriteMethod(view, "notes.save", "the source", "abc"); err != nil {
		t.Fatal(err)
	}
	if got, want := recorded(t, record), project+"|edit code set --hash abc notes.save\nthe source"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestGoCodePassesARefusalOn(t *testing.T) {
	view, _ := fakeWails(t, "echo 'Notes already has an action Save' >&2\nexit 1\n")
	err := (goCode{}).AddAction(view, "notes.Save", "")
	if err == nil || err.Error() != "Notes already has an action Save" {
		t.Fatalf("err = %v", err)
	}
}

func TestMissingWails3SaysSo(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := wails3Path(); err == nil || !strings.Contains(err.Error(), "not on PATH") {
		t.Fatalf("err = %v", err)
	}
}

func TestCheckBuildsAsTheDevBuildDoes(t *testing.T) {
	for _, system := range []string{"darwin", "linux", "windows"} {
		if environment := checkEnvironment(system); environment[len(environment)-1] != "CGO_ENABLED=0" {
			t.Fatalf("%s: checked with %v", system, environment[len(environment)-1])
		}
		purego := slices.Contains(checkFlags(system), "purego")
		if purego != (system != "windows") {
			t.Fatalf("%s: %v", system, checkFlags(system))
		}
	}
}
