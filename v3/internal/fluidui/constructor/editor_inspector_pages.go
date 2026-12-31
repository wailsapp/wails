package constructor

import (
	"slices"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// inspectorPage is a page of the Inspector that a feature adds from its own file, so that
// the Database, Table, Form and Rule pages each live beside the rest of their feature
// rather than in editor_inspector.go. A feature registers its page once, from an init
// function:
//
//	func init() {
//		registerInspectorPage(inspectorPage{
//			Label:   "Data",
//			Icon:    lucide.Database,
//			Offered: func(e *Editor) bool { return viewdoc.IsViewFile(e.Path) },
//			Fields:  (*Editor).dataPageFields,
//		})
//	}
//
// The Inspector gives the page its tab, in the strip with the built-in ones, and the
// tab's heading. Fields builds only what goes under them; the Inspector places it to the
// panel's width, keeps the tab strip in view as the page scrolls, and puts the keyboard
// back where it was after a rebuild, as it does for its own pages.
type inspectorPage struct {
	// Label is the tab's name, its tooltip and the heading under the strip. It is unique
	// among the Inspector's tabs.
	Label string
	// Icon is drawn in the tab.
	Icon lucide.Icon
	// Before is the tab this one goes in front of. Left empty, or naming a tab that is
	// not shown, the page goes in front of History, or last when History is not shown.
	Before string
	// Offered reports whether the page is a tab for what is open. Nil offers it always.
	Offered func(e *Editor) bool
	// Fields builds the page's widgets. Each is parented to parent and placed with
	// absolute(0, *y, width, height), from *y down, moving *y past itself, as the
	// built-in pages' fields are. A page that fails returns an error; the Inspector says
	// so and keeps its tabs, so another page is one press away.
	Fields func(e *Editor, parent string, width float64, y *float64) ([]*fluidui.Widget, error)
}

// inspectorPages are the pages features have added, in the order they were added.
var inspectorPages struct {
	sync.Mutex
	list []inspectorPage
}

// registerInspectorPage adds a page to every editor's Inspector. It panics on a page
// with no label or no fields, or a label already taken, as a mistake in the program. The
// function it returns takes the page out again, for a test.
func registerInspectorPage(page inspectorPage) (remove func()) {
	if page.Label == "" || page.Fields == nil {
		panic("constructor: an Inspector page needs a label and its fields")
	}
	if _, builtIn := inspectorTabIcons[page.Label]; builtIn {
		panic("constructor: the Inspector already has a " + page.Label + " page")
	}
	inspectorPages.Lock()
	defer inspectorPages.Unlock()
	if slices.ContainsFunc(inspectorPages.list, func(p inspectorPage) bool { return p.Label == page.Label }) {
		panic("constructor: the Inspector already has a " + page.Label + " page")
	}
	inspectorPages.list = append(inspectorPages.list, page)
	return func() {
		inspectorPages.Lock()
		defer inspectorPages.Unlock()
		inspectorPages.list = slices.DeleteFunc(inspectorPages.list, func(p inspectorPage) bool { return p.Label == page.Label })
	}
}

// addedInspectorPages is a copy of the registered pages, taken under the lock.
func addedInspectorPages() []inspectorPage {
	inspectorPages.Lock()
	defer inspectorPages.Unlock()
	return slices.Clone(inspectorPages.list)
}

// isAddedInspectorPage reports whether a label is a registered page's, without asking
// the page whether it is offered: describing a page that failed must not run it again.
func isAddedInspectorPage(label string) bool {
	return slices.ContainsFunc(addedInspectorPages(), func(p inspectorPage) bool { return p.Label == label })
}

// offered asks a page whether it is offered now. One whose question panics is not: the
// strip is laid out where nothing could show why.
func (page inspectorPage) offered(e *Editor) (yes bool) {
	if page.Offered == nil {
		return true
	}
	defer func() {
		if recover() != nil {
			yes = false
		}
	}()
	return page.Offered(e)
}

// addedInspectorPage is the registered page with this label, if one is offered now.
func (e *Editor) addedInspectorPage(label string) (inspectorPage, bool) {
	for _, page := range addedInspectorPages() {
		if page.Label == label && page.offered(e) {
			return page, true
		}
	}
	return inspectorPage{}, false
}

// withAddedInspectorPages puts the registered pages that are offered now among the
// built-in tabs.
func (e *Editor) withAddedInspectorPages(labels []string) []string {
	for _, page := range addedInspectorPages() {
		if !page.offered(e) {
			continue
		}
		at := slices.Index(labels, page.Before)
		if page.Before == "" || at < 0 {
			at = slices.Index(labels, "History")
		}
		if at < 0 {
			at = len(labels)
		}
		labels = slices.Insert(labels, at, page.Label)
	}
	return labels
}

// inspectorTabIcon is the icon drawn in a tab, the built-in pages' or an added one's.
func inspectorTabIcon(label string) lucide.Icon {
	if icon, ok := inspectorTabIcons[label]; ok {
		return icon
	}
	for _, page := range addedInspectorPages() {
		if page.Label == label {
			return page.Icon
		}
	}
	return lucide.PanelRight
}

// buildAddedInspector builds a registered page under the Inspector's tab strip.
func (e *Editor) buildAddedInspector(page inspectorPage, parent string, width float64) error {
	root := &fluidui.Widget{ID: "editor:inspector", Parent: parent, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{X: 12, Y: 10, W: width}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(width)}}
	defs := []*fluidui.Widget{root}
	y := 0.0
	defs = append(defs, e.inspectorTabs(root.ID, width, &y)...)
	fields, err := page.Fields(e, root.ID, width, &y)
	if err != nil {
		return err
	}
	defs = append(defs, fields...)
	root.Bounds.X = 0
	root.Flex.Width = fluidui.Percent(100)
	fitInspectorFields(defs[1:])
	root.Flex.Height = fluidui.Px(y + 16)
	if err := e.installInspector(defs); err != nil {
		return err
	}
	if e.inspectorFocus != "" {
		e.UI.RestoreFocus(e.inspectorFocus)
		e.inspectorFocus = ""
	}
	e.revealPending() // editor_rules_reveal.go
	return nil
}
