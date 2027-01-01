package viewgen

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/mod/modfile"
	"gopkg.in/yaml.v3"
)

const (
	viewsFolder  = "views"
	wailsModule  = "github.com/wailsapp/wails/v3"
	viewFileGlob = "*.view.json"
	// toolkitVersion is what a go.mod requires of a toolkit that a replace line provides,
	// which makes the number immaterial.
	toolkitVersion = "v3.0.0-dev"
)

// toolkitModules are what a project's go.mod replaces with a toolkit checkout, and
// where each one is inside it. The template's go.mod has a line for each, which a
// test holds to.
var toolkitModules = []struct{ module, folder string }{
	{wailsModule, "v3"},
}

// toolkitEngine is the toolkit's renderer, inside the v3 module: a checkout without it
// is not one a project can be pointed at.
const toolkitEngine = "v3/internal/fluidui/gpu"

// retiredToolkitModules were toolkit modules that a project's go.mod replaced with a
// checkout's copy. They are part of the v3 module now, and their lines go.
var retiredToolkitModules = []string{"github.com/hajimehoshi/ebiten/v2", "github.com/go-text/typesetting"}

// Location is what a folder turned out to be. Root is the project to open, and
// is empty when there is none; Note then says why, if the folder looked like one.
// Moved is the project when the reason is that its toolkit is not where go.mod
// says, which PointAtToolkit can put right.
type Location struct {
	Root, Note, Moved string
}

// Locate finds the project dir belongs to. The nearest go.mod decides: a module
// inside a project is its own thing, and a folder of views with no module cannot
// be compiled by anything.
func Locate(dir string) Location {
	for current := dir; ; current = filepath.Dir(current) {
		if isFile(filepath.Join(current, "go.mod")) {
			views := len(viewFiles(current)) > 0
			if !views && !writtenInGo(current) {
				return Location{Note: withoutViews(current)}
			}
			problem, moved := toolkitProblem(current)
			switch {
			case moved:
				return Location{Note: problem, Moved: current}
			case problem != "":
				return Location{Note: problem}
			case !views:
				return Location{Note: withoutViews(current)}
			}
			return Location{Root: current}
		}
		if current == filepath.Dir(current) {
			return Location{}
		}
	}
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func viewFiles(root string) []string {
	views, _ := filepath.Glob(filepath.Join(root, viewsFolder, viewFileGlob))
	return views
}

// writtenInGo reports a native project, whose build/config.yml says so, as a web
// project's does not. Without views, all of it is Go.
func writtenInGo(root string) bool {
	if data, err := os.ReadFile(filepath.Join(root, "wails.yaml")); err == nil {
		var manifest struct {
			Project struct {
				Native bool `yaml:"native"`
			} `yaml:"project"`
		}
		return yaml.Unmarshal(data, &manifest) == nil && manifest.Project.Native
	}
	data, err := os.ReadFile(filepath.Join(root, "build", "config.yml"))
	if err != nil {
		return false
	}
	var config struct {
		Native bool `yaml:"native"`
	}
	return yaml.Unmarshal(data, &config) == nil && config.Native
}

// withoutViews names what a folder is, because Constructor never converts one.
func withoutViews(root string) string {
	if writtenInGo(root) {
		return filepath.Base(root) + " is written in Go, so Constructor has no views to draw. Edit main.go in your editor, run wails3 dev there to see it, and wails3 shot for a picture."
	}
	for _, marker := range []string{"wails.yaml", filepath.Join("build", "config.yml"), filepath.Join("frontend", "package.json")} {
		if _, err := os.Stat(filepath.Join(root, marker)); err == nil {
			return filepath.Base(root) + " is a Wails web project. Constructor edits native views, and does not convert it."
		}
	}
	return filepath.Base(root) + " is a Go module with no views, so there is nothing to open here."
}

// toolkitProblem says what stops a project's go.mod from finding its toolkit.
// moved means a replace line names a folder that is not there.
func toolkitProblem(root string) (problem string, moved bool) {
	module, err := readModule(root)
	if err != nil {
		return fmt.Sprintf("%s has a go.mod that cannot be read: %v", filepath.Base(root), err), false
	}
	for _, toolkit := range toolkitModules {
		target := replaceTarget(root, module, toolkit.module)
		if target == "" {
			continue
		}
		if _, err := os.Stat(target); err != nil {
			return fmt.Sprintf("%s builds against %s, which is not there. Its go.mod's replace line for %s has to change: choose Point at this toolkit in Constructor, or run wails3 edit toolkit in the project.", filepath.Base(root), target, toolkitModuleNames()), true
		}
	}
	return "", false
}

func toolkitModuleNames() string {
	names := make([]string, len(toolkitModules))
	for i, toolkit := range toolkitModules {
		names[i] = toolkit.module
	}
	if len(names) == 1 {
		return names[0]
	}
	last := len(names) - 1
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

// PointAtToolkit rewrites a project's replace lines for the toolkit checkout, the
// way wails3 init writes them, and leaves the rest of go.mod alone. It reports whether
// go.mod lacked the toolkit altogether, as a replace does nothing without a require;
// such a go.mod needs go mod tidy, which is more than this package can run.
func PointAtToolkit(root, checkout string) (bool, error) {
	module, err := readModule(root)
	if err != nil {
		return false, err
	}
	if _, err := os.Stat(filepath.Join(checkout, filepath.FromSlash(toolkitEngine))); err != nil {
		return false, fmt.Errorf("the toolkit at %s has no %s", checkout, toolkitEngine)
	}
	for _, retired := range retiredToolkitModules {
		if err := module.DropReplace(retired, ""); err != nil {
			return false, err
		}
	}
	for _, toolkit := range toolkitModules {
		target := filepath.Join(checkout, filepath.FromSlash(toolkit.folder))
		if _, err := os.Stat(target); err != nil {
			return false, fmt.Errorf("the toolkit at %s has no %s", checkout, toolkit.folder)
		}
		if err := module.AddReplace(toolkit.module, "", replacePath(root, target), ""); err != nil {
			return false, err
		}
	}
	required := slices.ContainsFunc(module.Require, func(line *modfile.Require) bool { return line.Mod.Path == wailsModule })
	if !required {
		if err := module.AddRequire(wailsModule, toolkitVersion); err != nil {
			return false, err
		}
	}
	module.Cleanup()
	formatted, err := module.Format()
	if err != nil {
		return false, err
	}
	return !required, os.WriteFile(filepath.Join(root, "go.mod"), formatted, 0o644)
}

// replacePath is relative where it can be, measured between the real folders,
// because go reads a relative replace from the real folder too.
func replacePath(root, target string) string {
	realRoot, realTarget := resolved(root), resolved(target)
	relative, err := filepath.Rel(realRoot, realTarget)
	if err != nil {
		return filepath.ToSlash(realTarget) // another drive
	}
	relative = filepath.ToSlash(relative)
	if relative != ".." && !strings.HasPrefix(relative, "../") {
		relative = "./" + relative
	}
	return relative
}

func resolved(path string) string {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	if real, err := filepath.EvalSymlinks(absolute); err == nil {
		return real
	}
	return absolute
}

// ToolkitTarget returns the absolute folder a project's go.mod replaces the Wails
// module with, or nothing when it has no local replacement.
func ToolkitTarget(root string) (string, error) {
	module, err := readModule(root)
	if err != nil {
		return "", err
	}
	return replaceTarget(root, module, wailsModule), nil
}

func readModule(root string) (*modfile.File, error) {
	path := filepath.Join(root, "go.mod")
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return modfile.Parse(path, source, nil)
}

// replaceTarget is the absolute folder go.mod replaces a module with, if any.
func replaceTarget(root string, module *modfile.File, name string) string {
	for _, replace := range module.Replace {
		if replace.Old.Path == name && replace.New.Version == "" {
			if filepath.IsAbs(replace.New.Path) {
				return filepath.Clean(replace.New.Path)
			}
			return filepath.Join(root, filepath.FromSlash(replace.New.Path))
		}
	}
	return ""
}

// FirstView chooses the view to open in a project. It prefers the one main.go
// loads first, which is the one a person thinks of as the application, over
// whichever sorts first.
func FirstView(root string) (string, error) {
	views := viewFiles(root)
	if len(views) == 0 {
		return "", fmt.Errorf("no view files in %s", filepath.Join(root, viewsFolder))
	}
	slices.Sort(views)
	source, err := os.ReadFile(filepath.Join(root, "main.go"))
	if err != nil {
		return views[0], nil
	}
	first, position := views[0], -1
	for _, view := range views {
		at := bytes.Index(source, []byte(`"`+filepath.Base(view)+`"`))
		if at >= 0 && (position < 0 || at < position) {
			first, position = view, at
		}
	}
	return first, nil
}
