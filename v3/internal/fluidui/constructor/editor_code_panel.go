package constructor

import (
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// codeFileVerb is the control a warning about unsaved text sends the person back to.
const codeFileVerb = "a file in the list"

// codeFileOptions lists the project's Go that a person writes: what wails3 edit
// generates is left out, and the file in the panel is always there to be shown.
func (e *Editor) codeFileOptions(current string) []fluidui.SelectOption {
	var names []string
	folders := []string{filepath.Dir(e.Path)}
	if project, err := ProjectDirectory(e.Path); err == nil {
		folders = append(folders, project)
	}
	for _, folder := range folders {
		files, _ := filepath.Glob(filepath.Join(folder, "*.go"))
		for _, file := range files {
			if !strings.HasSuffix(file, "_gen.go") {
				names = append(names, filepath.ToSlash(e.projectPath(file)))
			}
		}
	}
	names = append(names, current)
	slices.Sort(names)
	names = slices.Compact(names)
	options := make([]fluidui.SelectOption, len(names))
	for i, name := range names {
		options[i] = fluidui.SelectOption{Value: name, Label: name}
	}
	return options
}

// fileShown is the panel's file as the list names it.
func (cs *codeState) fileShown() string {
	e := cs.e
	return filepath.ToSlash(e.projectPath(cs.panel.method.File))
}

// tickFile moves to the file chosen in the list, once the list is not in the
// middle of its own event. Refused, because of unsaved text, the list goes back.
func (cs *codeState) tickFile() bool {
	e := cs.e
	target := cs.moveTo
	if target == "" {
		return false
	}
	cs.moveTo = ""
	e.openProjectFile(target)
	return true
}

// expandPastedTabs gives pasted text the indent the panel shows everywhere else,
// because text fields draw no tab. It is typed-in text, so the caret stays put.
func (e *Editor) expandPastedTabs() bool {
	source := e.widgets[codeSource]
	if e.code.panel == nil || source == nil || !strings.Contains(source.Text, "\t") {
		return false
	}
	shown := shownSource(source.Text)
	if shown == source.Text {
		return false // what is left is inside string literals
	}
	_, caret, _ := e.UI.Selection(codeSource)
	runes := []rune(source.Text)
	at := utf8.RuneCountInString(shownSource(string(runes[:min(caret, len(runes))])))
	source.Text = shown
	e.reportBuild(e.UI.SetSelection(codeSource, at, at))
	return true
}
