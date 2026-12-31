package constructor

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// paletteKey is what the components the Library offers are made from, beside its
// search, size and folds, which rebuild it when they change: the file, the stage, the
// component being edited and the project's own components. An edit to the design
// changes none of these unless it makes or takes away a component, so the Library is
// not built again for every edit, which at three hundred components took a third of
// the time of a property edit's frame.
func (e *Editor) paletteKey() string {
	var made []string
	for _, spec := range viewdoc.Components() {
		if spec.Category == "project" {
			made = append(made, spec.Type+"\x00"+spec.Label)
		}
	}
	component := ""
	if e.component != nil {
		component = e.component.name
	}
	return fmt.Sprint(e.Path, "\x00", e.stage, "\x00", e.start != nil, "\x00", component, "\x00", strings.Join(made, "\x01"))
}
