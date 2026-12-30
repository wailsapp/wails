package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

const (
	cliTimeout   = 20 * time.Second
	checkTimeout = 3 * time.Minute
	// launchWait is how long a launcher has to report failure. One still running by
	// then is an editor that stays open, so it worked.
	launchWait = 2 * time.Second
	// A build error that shows more than this is a wall of text beside a method.
	checkLines = 3
)

// goCode changes a project's Go by running wails3, which is the only place Go is
// written: Constructor calls the CLI and never reimplements it.
type goCode struct{}

// wails3Path prefers the -wails3 flag, so a project is edited by the wails3 that
// opened it, and otherwise whichever is on PATH.
func wails3Path() (string, error) {
	if option := flag.Lookup("wails3"); option != nil && option.Value.String() != "" {
		return option.Value.String(), nil
	}
	path, err := exec.LookPath("wails3")
	if err != nil {
		return "", errors.New("wails3 is not on PATH, so Constructor cannot change Go")
	}
	return path, nil
}

// projectDirectory is the folder wails3 edit works from.
func projectDirectory(view string) (string, error) {
	path, err := filepath.Abs(view)
	if err != nil {
		return "", err
	}
	views := filepath.Dir(path)
	if filepath.Base(views) != "views" {
		return "", fmt.Errorf("%s is not in a project's views folder, so it has no Go to change", filepath.Base(view))
	}
	return filepath.Dir(views), nil
}

// reason finds what a failed command said. Refusals are one line on stderr, last
// in anything else a tool might have logged on the way there.
func reason(stderr, stdout []byte, err error) error {
	for _, output := range [][]byte{stderr, stdout} {
		lines := strings.Split(strings.TrimSpace(string(output)), "\n")
		if line := strings.TrimSpace(lines[len(lines)-1]); line != "" {
			return errors.New(line)
		}
	}
	return err
}

func (goCode) run(view, stdin string, args ...string) ([]byte, error) {
	project, err := projectDirectory(view)
	if err != nil {
		return nil, err
	}
	wails3, err := wails3Path()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), cliTimeout)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, wails3, args...)
	cmd.Dir = project
	// Fixing imports must not hold a save up waiting for the module proxy.
	cmd.Env = append(os.Environ(), "NO_COLOR=1", "GOPROXY=off")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(stdin), &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, reason(stderr.Bytes(), stdout.Bytes(), err)
	}
	return stdout.Bytes(), nil
}

// AddProperty adds state to the view's model.
func (g goCode) AddProperty(view, name, kind string) error {
	_, err := g.run(view, "", "edit", "add", "property", name, kind)
	return err
}

// AddAction adds a method to the view's model, given takes if it names a struct.
func (g goCode) AddAction(view, name, takes string) error {
	args := []string{"edit", "add", "action"}
	if takes != "" {
		args = append(args, "--takes", takes)
	}
	_, err := g.run(view, "", append(args, name)...)
	return err
}

// RemoveProperty takes unused state off the view's model.
func (g goCode) RemoveProperty(view, name, kind string) error {
	args := []string{"edit", "remove", "property"}
	if kind != "" {
		args = append(args, "--type", kind)
	}
	_, err := g.run(view, "", append(args, name)...)
	return err
}

// RemoveAction takes an unused stub off the view's model.
func (g goCode) RemoveAction(view, name string) error {
	_, err := g.run(view, "", "edit", "remove", "action", name)
	return err
}

// Uses asks what removing each member of the view's model would meet.
func (g goCode) Uses(view string) ([]constructor.MemberUse, error) {
	data, err := g.run(view, "", "edit", "code", "uses", filepath.Base(view))
	if err != nil {
		return nil, err
	}
	var uses []constructor.MemberUse
	if err := json.Unmarshal(data, &uses); err != nil {
		return nil, fmt.Errorf("wails3 printed something unexpected: %w", err)
	}
	return uses, nil
}

// New adds a view, component or theme with wails3 edit new.
func (g goCode) New(view, kind, name string) (string, error) {
	if _, err := g.run(view, "", "edit", "new", kind, name); err != nil {
		return "", errors.New(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(err.Error()), "ERROR")))
	}
	project, err := projectDirectory(view)
	if err != nil {
		return "", err
	}
	views := filepath.Join(project, "views")
	switch kind {
	case constructor.NewComponentFile:
		return filepath.Join(views, viewdoc.ComponentsDir, name+viewdoc.ComponentExtension), nil
	case constructor.NewThemeFile:
		return filepath.Join(views, skins.ThemesDir, name+skins.ThemeExtension), nil
	}
	return filepath.Join(views, name+viewdoc.ViewFileSuffix), nil
}

type methodJSON struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Source  string `json:"source"`
	Hash    string `json:"hash"`
	Problem string `json:"problem"`
}

func decodeFile(view string, data []byte) (constructor.FileCode, error) {
	var method methodJSON
	if err := json.Unmarshal(data, &method); err != nil {
		return constructor.FileCode{}, fmt.Errorf("wails3 printed something unexpected: %w", err)
	}
	project, err := projectDirectory(view)
	if err != nil {
		return constructor.FileCode{}, err
	}
	location := constructor.SourceLocation{File: filepath.Join(project, filepath.FromSlash(method.File)), Line: method.Line}
	return constructor.FileCode{MethodCode: constructor.MethodCode{SourceLocation: location, Source: method.Source, Hash: method.Hash}, Problem: method.Problem}, nil
}

func decodeMethod(view string, data []byte) (constructor.MethodCode, error) {
	file, err := decodeFile(view, data)
	return file.MethodCode, err
}

// ReadMethod fetches an action's source.
func (g goCode) ReadMethod(view, name string) (constructor.MethodCode, error) {
	data, err := g.run(view, "", "edit", "code", "get", name)
	if err != nil {
		return constructor.MethodCode{}, err
	}
	return decodeMethod(view, data)
}

// WriteMethod replaces an action's source.
func (g goCode) WriteMethod(view, name, source, hash string) (constructor.MethodCode, error) {
	data, err := g.run(view, source, "edit", "code", "set", "--hash", hash, name)
	if err != nil {
		return constructor.MethodCode{}, err
	}
	return decodeMethod(view, data)
}

// ReadFile fetches a whole Go file.
func (g goCode) ReadFile(view, target string) (constructor.FileCode, error) {
	data, err := g.run(view, "", "edit", "code", "get-file", target)
	if err != nil {
		return constructor.FileCode{}, err
	}
	return decodeFile(view, data)
}

// WriteFile replaces a whole Go file.
func (g goCode) WriteFile(view, target, source, hash string) (constructor.FileCode, error) {
	data, err := g.run(view, source, "edit", "code", "set-file", "--hash", hash, target)
	if err != nil {
		return constructor.FileCode{}, err
	}
	return decodeFile(view, data)
}

// Where finds a property or action.
func (g goCode) Where(view, name string) (constructor.SourceLocation, error) {
	data, err := g.run(view, "", "edit", "code", "where", name)
	if err != nil {
		return constructor.SourceLocation{}, err
	}
	method, err := decodeMethod(view, data)
	return method.SourceLocation, err
}

// Open shows a file in the system's editor, trying each way to reach one until
// something has actually opened it.
func (goCode) Open(location constructor.SourceLocation) (atLine bool, err error) {
	for _, cmd := range editorCommands(location, exec.LookPath, os.Getenv, runtime.GOOS) {
		if launch(cmd) == nil {
			return goesToLine(cmd, location), nil
		}
	}
	return false, fmt.Errorf("No editor is registered for %s files, and $VISUAL and $EDITOR name none that opens a window.", filepath.Ext(location.File))
}

// goesToLine reports whether a command was given the line, which only the editors
// editorCommand knows are.
func goesToLine(cmd *exec.Cmd, location constructor.SourceLocation) bool {
	return slices.Contains(cmd.Args, fmt.Sprintf("%s:%d", location.File, location.Line)) || slices.Contains(cmd.Args, "--line")
}

// launch runs a command that opens something, and waits to hear that it could. A
// launcher such as open exits with what happened; an editor that keeps running is
// open, and is left to it.
func launch(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(launchWait):
		return nil
	}
}

// editorCommands lists the ways to open a place, best first: an editor that can go
// to a line, the system's choice for the file, then what the environment names.
func editorCommands(location constructor.SourceLocation, find func(string) (string, error), getenv func(string) string, system string) []*exec.Cmd {
	commands := []*exec.Cmd{editorCommand(location, find, system)}
	last := systemEditor(location, system)
	if commands[0].Path != last.Path {
		commands = append(commands, last)
	}
	for _, variable := range []string{"VISUAL", "EDITOR"} {
		fields := strings.Fields(getenv(variable))
		if len(fields) == 0 || terminalEditors[filepath.Base(fields[0])] {
			continue
		}
		if path, err := find(fields[0]); err == nil {
			commands = append(commands, exec.Command(path, append(fields[1:], location.File)...))
		}
	}
	return commands
}

// terminalEditors need a terminal, and Constructor has none to give them: run
// anyway they sit unseen, and look like success.
var terminalEditors = map[string]bool{"vi": true, "vim": true, "nvim": true, "nano": true, "pico": true, "ed": true, "ex": true, "micro": true, "hx": true, "kak": true, "joe": true, "mg": true}

// editorCommand prefers an editor that can go to a line, and otherwise settles for
// opening the file.
func editorCommand(location constructor.SourceLocation, find func(string) (string, error), system string) *exec.Cmd {
	position := fmt.Sprintf("%s:%d", location.File, location.Line)
	for _, editor := range []struct {
		name string
		args []string
	}{
		{"code", []string{"--goto", position}},
		{"cursor", []string{"--goto", position}},
		{"zed", []string{position}},
		{"subl", []string{position}},
		{"goland", []string{"--line", fmt.Sprint(location.Line), location.File}},
	} {
		if path, err := find(editor.name); err == nil {
			return exec.Command(path, editor.args...)
		}
	}
	return systemEditor(location, system)
}

func systemEditor(location constructor.SourceLocation, system string) *exec.Cmd {
	switch system {
	case "darwin":
		return exec.Command("open", "-t", location.File)
	case "windows":
		return exec.Command("cmd", "/c", "start", "", location.File)
	}
	return exec.Command("xdg-open", location.File)
}

// checkEnvironment builds as the Taskfile's dev build does, so that a check reuses what
// that compiled and does not compile the C in the toolkit a second time. Constructor
// itself runs without cgo; the application does not.
// checkEnvironment and checkFlags build the project as wails3 dev does for a
// Constructor project: with Go alone, the Go-only backend on Linux and macOS, so
// checking it asks for no C compiler or SDK.
func checkEnvironment(string) []string {
	return append(os.Environ(), "CGO_ENABLED=0")
}

func checkFlags(system string) []string {
	flags := []string{"build", "-buildvcs=false"}
	if system == "linux" || system == "darwin" {
		flags = append(flags, "-tags", "purego")
	}
	return append(flags, "-o", os.DevNull)
}

// Check brings the generated files up to date with the Go, then compiles the whole
// project: the main package as well as the views, because a change to a model breaks
// what uses it there, and main.go can be edited here too. It costs little beside
// the rebuild wails3 dev is running. Sync fails only on text the compiler has more
// to say about.
func (g goCode) Check(view string) error {
	_, _ = g.run(view, "", "edit", "sync")
	project, err := projectDirectory(view)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
	defer cancel()
	build := func() ([]byte, error) {
		// The null device is how go build keeps nothing, however many packages it is given.
		cmd := exec.CommandContext(ctx, "go", append(checkFlags(runtime.GOOS), projectPackages(ctx, project)...)...)
		cmd.Dir = project
		cmd.Env = checkEnvironment(runtime.GOOS)
		return cmd.CombinedOutput()
	}
	output, err := build()
	if err == nil {
		return nil
	}
	if strings.Contains(string(output), noToolkit) {
		return errors.New(noToolkitHelp)
	}
	if needsModules(string(output)) {
		if err := tidyModules(project); err != nil {
			return err
		}
		if output, err = build(); err == nil {
			return nil
		}
	}
	return errors.New(cmp.Or(buildErrors(string(output)), err.Error()))
}

// tidyTimeout allows for fetching what a new import needs.
const tidyTimeout = 3 * time.Minute

// needsModules is go saying that go.mod or go.sum is behind what the code imports. A
// person has nothing to fix in the code, and go's advice needs a terminal.
func needsModules(output string) bool {
	for _, said := range []string{"missing go.sum entry", "no required module provides package", "is replaced but not required", "updates to go.mod needed"} {
		if strings.Contains(output, said) {
			return true
		}
	}
	return false
}

// tidyModules brings go.mod and go.sum up to what the code imports.
func tidyModules(project string) error {
	ctx, cancel := context.WithTimeout(context.Background(), tidyTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "mod", "tidy")
	cmd.Dir = project
	if output, err := cmd.CombinedOutput(); err != nil {
		lines := strings.Split(strings.TrimSpace(string(output)), "\n")
		return fmt.Errorf("This code imports a module that could not be fetched: %s", cmp.Or(lines[len(lines)-1], err.Error()))
	}
	return nil
}

// noToolkit is go saying a module does not require what views_gen.go imports. Its own
// advice, go get, cannot work: the toolkit is a local checkout, not a published module.
const (
	noToolkit     = "no required module provides package github.com/wailsapp/wails/v3/"
	noToolkitHelp = "This project's go.mod does not require the Wails toolkit, so its views cannot compile. Run wails3 edit toolkit in the project."
)

// projectPackages lists the project's own packages as go build wants them. What is
// under build/ is packaging for other platforms, which need not compile on this one.
func projectPackages(ctx context.Context, project string) []string {
	cmd := exec.CommandContext(ctx, "go", "list", "-e", "-f", "{{.Dir}}", "./...")
	cmd.Dir = project
	output, err := cmd.Output()
	packages := []string{}
	if err == nil {
		for _, directory := range strings.Split(strings.TrimSpace(string(output)), "\n") {
			relative, err := filepath.Rel(project, directory)
			if err == nil && relative != "build" && !strings.HasPrefix(relative, "build"+string(filepath.Separator)) {
				packages = append(packages, "./"+filepath.ToSlash(relative))
			}
		}
	}
	if len(packages) == 0 {
		return []string{"."}
	}
	return packages
}

// buildErrors keeps the compiler's own lines, on one line each: go indents the lines that
// continue an error with a tab, which the font has no glyph for.
func buildErrors(output string) string {
	var kept []string
	for _, line := range strings.Split(output, "\n") {
		if line != "" && !strings.HasPrefix(line, "# ") && !strings.Contains(line, "ld: warning") {
			kept = append(kept, strings.Join(strings.FieldsFunc(line, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " "))
		}
	}
	return strings.Join(kept[:min(len(kept), checkLines)], " · ")
}
