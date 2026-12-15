package commands

import (
	"bytes"
	_ "embed"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/pterm/pterm"
)

// MigrateFluidUIOptions are the flags of wails3 migrate fluidui.
type MigrateFluidUIOptions struct {
	Dir    string `name:"d" description:"The project to move to FluidUI" default:"."`
	DryRun bool   `name:"dry-run" description:"List what would change, and change nothing"`
	Prompt bool   `name:"prompt" description:"Print instructions for an AI agent to move the project, using this command, and stop"`
}

// migrateFluidUIPrompt is what an agent is given to move a project: this command does the
// renaming, and the agent builds, checks views and what the command cannot see, and
// compares a shot from before with one from after.
//
//go:embed migrate_fluidui_prompt.md
var migrateFluidUIPrompt string

// The names GPU UI had, and what FluidUI calls them. A project made before the rename
// uses the old ones, and migrate fluidui moves it across.
const (
	oldUIPackage      = "github.com/wailsapp/wails/v3/pkg/ui"
	newUIPackage      = "github.com/wailsapp/wails/v3/pkg/fluidui"
	oldUIName         = "ui"
	newUIName         = "fluidui"
	oldInternalTree   = "/internal/gpu-ui/"
	newInternalTree   = "/internal/fluidui/"
	oldInternalImport = "github.com/wailsapp/wails/v3/internal/gpu-ui"
	newInternalImport = "github.com/wailsapp/wails/v3/internal/fluidui"
	applicationImport = "github.com/wailsapp/wails/v3/pkg/application"
)

// gpuUIIdentifiers are the window API's names, old to new.
var gpuUIIdentifiers = map[string]string{
	"NewGPUWindow":     "NewFluidWindow",
	"GPUWindowOptions": "FluidWindowOptions",
}

// gpuUIText is what changes in any text file: environment variables, the window API, the
// packages' paths, and the template names a project's notes might quote.
var gpuUIText = []struct {
	old *regexp.Regexp
	new string
}{
	{regexp.MustCompile(regexp.QuoteMeta(oldUIPackage) + `\b`), newUIPackage},
	{regexp.MustCompile(regexp.QuoteMeta(oldInternalImport) + `\b`), newInternalImport},
	{regexp.MustCompile(regexp.QuoteMeta(oldInternalTree)), newInternalTree},
	{regexp.MustCompile(`\bWAILS_EXP_AURORA\b`), "WAILS_EXP_FLUIDUI"},
	{regexp.MustCompile(`\bWAILS_AURORA_([A-Z0-9_]+)\b`), "WAILS_FLUIDUI_$1"},
	{regexp.MustCompile(`\bGPU_UI_([A-Z0-9_]+)\b`), "FLUIDUI_$1"},
	{regexp.MustCompile(`\bGPUUI_([A-Z0-9_]+)\b`), "FLUIDUI_$1"},
	{regexp.MustCompile(`\bNewGPUWindow\b`), "NewFluidWindow"},
	{regexp.MustCompile(`\bGPUWindowOptions\b`), "FluidWindowOptions"},
	{regexp.MustCompile(`\bgpu-(starter|sidebar|tray|navbar|list-detail|wizard|launcher|motion|components)\b`), "fluid-$1"},
}

// toolkitModule is a go.mod line that replaced Ebitengine or go-text with the toolkit's
// copy. Both are part of the v3 module now (internal/fluidui/gpu and
// internal/fluidui/typesetting) and need no replace; emptyReplace is the block such
// lines leave behind.
var (
	toolkitModule = regexp.MustCompile(`(?m)^[ \t]*(?:replace[ \t]+)?github\.com/(?:hajimehoshi/ebiten/v2|go-text/typesetting)(?:[ \t]+v\S+)?[ \t]+=>[ \t]+\S*/internal/(?:gpu-ui|fluidui)/native/(?:ebiten|typesetting)"?[ \t]*\r?\n`)
	emptyReplace  = regexp.MustCompile(`(?m)^replace[ \t]*\([ \t]*\r?\n[ \t\r\n]*\)[ \t]*\r?\n`)
)

// gpuUIProse is what also changes in a project's Markdown: its code samples and the
// toolkit's name.
var gpuUIProse = []struct {
	old *regexp.Regexp
	new string
}{
	{regexp.MustCompile(`(^|[^\w.]|\.\.\.)ui\.([A-Z]\w*)`), "${1}fluidui.$2"},
	{regexp.MustCompile(`/experimental/gpu-ui/`), "/experimental/fluidui/"},
	{regexp.MustCompile(`\bGPU UI\b`), "FluidUI"},
	{regexp.MustCompile(`\bpkg/ui\b`), "pkg/fluidui"},
}

// MigrateFluidUI moves a project from GPU UI's names to FluidUI's: Go imports and code,
// go.mod's paths into the toolkit, environment variables, and the project's notes.
func MigrateFluidUI(options *MigrateFluidUIOptions) error {
	if options.Prompt {
		fmt.Print(migrateFluidUIPrompt)
		return nil
	}
	root, err := filepath.Abs(options.Dir)
	if err != nil {
		return err
	}
	changed, err := migrateFluidUITree(root, !options.DryRun)
	if err != nil {
		return err
	}
	if len(changed) == 0 {
		pterm.Info.Println("Nothing here uses GPU UI's old names.")
		return nil
	}
	verb := "Changed"
	if options.DryRun {
		verb = "Would change"
	}
	pterm.Info.Printf("%s %d files:\n", verb, len(changed))
	for _, path := range changed {
		rel, _ := filepath.Rel(root, path)
		fmt.Println("  " + rel)
	}
	if !options.DryRun {
		pterm.Info.Println("Run go mod tidy and go build ./... to check, and wails3 edit sync if the project has views.")
	}
	return nil
}

// migrateFluidUITree rewrites every file under root that uses an old name, and returns
// the ones it changed, or would.
func migrateFluidUITree(root string, write bool) ([]string, error) {
	var changed []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "vendor", ".wails", ".task":
				return filepath.SkipDir
			}
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		next, err := migrateFluidUIFile(path, data)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if bytes.Equal(next, data) {
			return nil
		}
		changed = append(changed, path)
		if write {
			info, err := d.Info()
			if err != nil {
				return err
			}
			return os.WriteFile(path, next, info.Mode().Perm())
		}
		return nil
	})
	return changed, err
}

// migrateFluidUIFile is a file with the new names. A file it has no business with comes
// back as it was.
func migrateFluidUIFile(path string, data []byte) ([]byte, error) {
	name := filepath.Base(path)
	ext := strings.ToLower(filepath.Ext(name))
	if bytes.IndexByte(data, 0) >= 0 {
		return data, nil // binary
	}
	switch {
	case ext == ".go":
		return migrateFluidUIGo(data)
	case ext == ".md" || ext == ".mdx":
		return migrateFluidUIText(migrateFluidUIText(data, gpuUIText), gpuUIProse), nil
	case name == "go.mod":
		return emptyReplace.ReplaceAll(toolkitModule.ReplaceAll(migrateFluidUIText(data, gpuUIText), nil), nil), nil
	case slices.Contains([]string{".mod", ".work", ".yaml", ".yml", ".json", ".sh", ".ps1", ".bat", ".cmd", ".txt", ".toml", ".env", ".tmpl"}, ext),
		strings.HasPrefix(name, "Taskfile"), name == "Makefile", name == ".envrc":
		return migrateFluidUIText(data, gpuUIText), nil
	}
	return data, nil
}

func migrateFluidUIText(data []byte, rules []struct {
	old *regexp.Regexp
	new string
}) []byte {
	for _, rule := range rules {
		data = rule.old.ReplaceAll(data, []byte(rule.new))
	}
	return data
}

// migrateFluidUIGo rewrites a Go file: the toolkit's imports, the package's name where
// the file uses it, and the window API. Only what refers to the package changes: a
// variable or parameter called ui stays as it is.
func migrateFluidUIGo(data []byte) ([]byte, error) {
	if !bytes.Contains(data, []byte(oldUIPackage)) && !bytes.Contains(data, []byte(oldInternalImport)) &&
		!bytes.Contains(data, []byte("GPUWindow")) {
		return data, nil
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", data, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	renameQualifier := false
	application := ""
	changed := false
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		if path == applicationImport {
			application = "application"
			if spec.Name != nil {
				application = spec.Name.Name
			}
		}
		next := path
		switch {
		case path == oldUIPackage || strings.HasPrefix(path, oldUIPackage+"/"):
			next = newUIPackage + strings.TrimPrefix(path, oldUIPackage)
			if path == oldUIPackage {
				// No alias, or one that only said the package's own name: the package
				// is now called fluidui, and so is every use of it here.
				if spec.Name == nil || spec.Name.Name == oldUIName {
					spec.Name = nil
					renameQualifier = true
				}
			}
		case path == oldInternalImport || strings.HasPrefix(path, oldInternalImport+"/"):
			next = newInternalImport + strings.TrimPrefix(path, oldInternalImport)
		}
		if next != path {
			spec.Path.Value = strconv.Quote(next)
			changed = true
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		selector, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if renamed, ok := gpuUIIdentifiers[selector.Sel.Name]; ok {
			// NewGPUWindow is a method, on whatever holds the window manager; the
			// options are a type of the application package.
			x, isIdent := selector.X.(*ast.Ident)
			if selector.Sel.Name == "NewGPUWindow" || isIdent && x.Name == application && x.Obj == nil {
				selector.Sel.Name = renamed
				changed = true
			}
		}
		// An identifier the parser could not resolve in the file is a package name:
		// ui here is the import, not a variable called ui.
		if x, ok := selector.X.(*ast.Ident); ok && renameQualifier && x.Name == oldUIName && x.Obj == nil {
			x.Name = newUIName
			changed = true
		}
		return true
	})
	if !changed {
		return data, nil
	}
	var out bytes.Buffer
	if err := format.Node(&out, fset, file); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
