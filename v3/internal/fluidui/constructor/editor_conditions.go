package constructor

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/mod/modfile"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// Preview keeps a component's visibleWhen and enabledWhen as a running application
// does, through the same viewdoc.ConditionRuntime: the build has applied them to the
// first frame, and each Tick works them out again from what the controls hold. The
// design canvas has nothing to follow; its build dims what a condition hides.
//
// Preview also keeps what a component with remember set holds, for as long as the
// editor is open, by view file: leaving Preview and coming back starts it from there,
// as the next launch of the application does.

// mountPreviewConditions follows the conditions of the window just built, over rows,
// in place of any an earlier build followed.
func (e *Editor) mountPreviewConditions(window *viewdoc.Window, rows map[string][]map[string]string) {
	e.previewConditions.Close()
	e.previewConditions, e.previewBuiltFor = nil, ""
	if !e.Preview {
		return
	}
	e.previewBuiltFor = e.Path
	runtime := viewdoc.NewConditionRuntime(e.UI, window, datalogic.Expressions{})
	if runtime.Len() == 0 {
		return
	}
	// Preview shows this one view, so of the windows a condition can watch only its
	// own is open, as when the application starts.
	runtime.SetView(e.conditionView())
	runtime.SetBoundRows(rows)
	runtime.Tick()
	e.previewConditions = runtime
}

// conditionView is the name a window condition gives the open view's window: settings
// for settings.view.json, as the application names it. A constructor.json project's
// windows go by their IDs.
func (e *Editor) conditionView() string {
	if !viewdoc.IsViewFile(e.Path) {
		return ""
	}
	return viewdoc.ViewOfFile(e.Path)
}

func (e *Editor) tickPreviewConditions() bool {
	if !e.Preview {
		return false
	}
	e.notePreviewRemembered()
	return e.previewConditions.Tick()
}

// previewRememberedValues are what Preview builds its remembered components with.
func (e *Editor) previewRememberedValues() map[string]any {
	if !e.Preview {
		return nil
	}
	return e.previewRemembered[e.Path]
}

// notePreviewRemembered keeps what Preview's remembered components hold now.
func (e *Editor) notePreviewRemembered() {
	nodes := viewdoc.RememberedNodes(e.Document.CurrentWindow())
	if len(nodes) == 0 || e.previewBuiltFor != e.Path {
		return // the canvas shows the design until Preview builds it
	}
	if e.previewRemembered == nil {
		e.previewRemembered = map[string]map[string]any{}
	}
	kept := e.previewRemembered[e.Path]
	if kept == nil {
		kept = map[string]any{}
		e.previewRemembered[e.Path] = kept
	}
	for _, node := range nodes {
		if value, ok := viewdoc.RememberedValue(e.UI, node); ok {
			kept[node.ID] = value
		}
	}
}

// dropRememberedControls leaves a remembered component to start from what it kept when
// Preview opens over the design canvas, whose controls hold what the design says.
func (e *Editor) dropRememberedControls(controls map[string]previewControl, window *viewdoc.Window) {
	if e.previewBuiltFor == e.Path {
		return // Preview showing already: its controls hold what was typed
	}
	for _, node := range viewdoc.RememberedNodes(window) {
		for id := range controls {
			if id == viewdoc.WidgetID(node.ID) || strings.HasPrefix(id, viewdoc.WidgetID(node.ID)+"::") {
				delete(controls, id)
			}
		}
	}
}

// Forget remembered values starts every remembered component again from what the
// design says: in Preview, and in the project's application as wails3 dev and a build
// on this computer run it, whose remembered.json goes. An application that is open
// keeps what it holds in memory, and writes it again as its window closes.

func init() { registerEditorCommands((*Editor).rememberedCommands) }

const forgetRememberedCommand = "forget-remembered"

// rememberedAppFile is where the application of the project in folder keeps its
// remembered values on this computer, or "" when its module cannot be read. Tests
// point it at a folder of their own.
var rememberedAppFile = func(folder string) string {
	content, err := os.ReadFile(filepath.Join(folder, "go.mod"))
	if err != nil {
		return ""
	}
	module := modfile.ModulePath(content)
	if module == "" {
		return ""
	}
	file, err := viewdoc.RememberedPath(module)
	if err != nil {
		return ""
	}
	return file
}

func (e *Editor) rememberedCommands() []EditorCommand {
	if !viewdoc.IsViewFile(e.Path) {
		return nil
	}
	c := EditorCommand{ID: forgetRememberedCommand, Title: "Forget remembered values", Group: CommandGroupActions,
		Keywords: []string{"remember", "reset", "preview", "launch", "clear"}, Run: e.forgetRemembered}
	if len(e.previewRemembered) == 0 && !fileExists(rememberedAppFile(e.projectFolder())) {
		c.Disabled, c.DisabledReason = true, "Nothing is remembered: Preview and the application keep a value only for a component with Remember between launches on, once it has been used"
	}
	return []EditorCommand{c}
}

// forgetRemembered forgets what every remembered component held, in Preview and in the
// project's application on this computer.
func (e *Editor) forgetRemembered() {
	forgot := []string{}
	if len(e.previewRemembered) > 0 {
		e.previewRemembered = nil
		forgot = append(forgot, "Preview")
	}
	if file := rememberedAppFile(e.projectFolder()); file != "" {
		switch err := os.Remove(file); {
		case err == nil:
			forgot = append(forgot, "the application on this computer")
		case !errors.Is(err, fs.ErrNotExist):
			e.report(fmt.Errorf("could not forget what the application remembered: %w", err))
			return
		}
	}
	if e.Preview {
		// Built again as if Preview had just opened, its remembered components start
		// from the design rather than from what they hold now.
		e.previewBuiltFor = ""
		e.sceneDirty = true
	}
	if len(forgot) == 0 {
		e.Status = "Nothing was remembered"
		return
	}
	e.Status = "Forgot the values remembered in " + strings.Join(forgot, " and ")
}

func fileExists(file string) bool {
	if file == "" {
		return false
	}
	_, err := os.Stat(file)
	return err == nil
}
