package constructor

import (
	"strings"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// pickControl is a choice of many bound to what a source's current record picks
// through a link: students.picks.enrolment.
type pickControl struct {
	node, source, link string
}

// previewPickControls are the controls of a view bound to what a source's current
// record picks, in the view's order.
func previewPickControls(root *viewdoc.Node) []pickControl {
	var bound []pickControl
	root.Walk(func(n *viewdoc.Node) bool {
		bindings, _ := n.Bindings()
		source, link, ok := strings.Cut(bindings["value"].Source, ".picks.")
		if ok && source != "" && link != "" && !strings.HasSuffix(link, ".options") {
			bound = append(bound, pickControl{node: n.ID, source: source, link: link})
		}
		return true
	})
	return bound
}

// previewPicks are what the controls within scope pick for source's record, by link,
// as a save in the built app writes them.
func (e *Editor) previewPicks(source string, scope *viewdoc.Node) datalogic.Picks {
	var picks datalogic.Picks
	for _, control := range previewPickControls(scope) {
		node := e.Document.Node(control.node)
		if control.source != source || node == nil {
			continue
		}
		if picks == nil {
			picks = datalogic.Picks{}
		}
		picks[control.link] = datalogic.SplitPicks(viewdoc.ChosenOf(e.UI, node))
	}
	return picks
}

// showPreviewPicks shows in each choice of many what the record its source now edits
// picks, as the built app's form does when it edits another record.
func (e *Editor) showPreviewPicks(window *viewdoc.Window) {
	s := e.previewRun
	for _, control := range previewPickControls(window.Root) {
		node := e.Document.Node(control.node)
		object := s.sources[control.source].Object
		if !s.shown[control.source] || node == nil || object == "" {
			continue
		}
		key := s.current[control.source][s.objects[object].Key().ID]
		picked := s.memory.Picked(object, key)[control.link]
		viewdoc.SetChoice(e.UI, node, strings.Join(picked, ","))
	}
}
