package constructor

import (
	"cmp"
	"slices"
	"strings"
)

// The Inspector kept one scroll offset for every page. After a long page, a press on
// another component opened its page as far down, often past its end, and the person
// scrolled back up to find the fields they came for; a press on another tab did the
// same. Now each page is shown as it was last left, from the top the first time, when
// a pointer press chooses the component or a press chooses the tab. Two components of
// the same type on the same tab are laid out alike, so the offset stays between them:
// the field just edited on one is under the pointer on the next. A selection made from
// the keyboard keeps the offset too, so a field further down stays in reach while the
// selection walks.

// inspectorNav is each Inspector page's offset as it was left.
type inspectorNav struct {
	// page is the page last built, and kind its tab with the type of the one component
	// it is for, when it is for one.
	page, kind string
	offsets    map[string]float64
	// pointed is the component a pointer press last chose, as the last build saw it.
	pointed string
	// byTab says the tab strip changed the page, which then starts at its top.
	byTab bool
}

// inspectorNavLimit is how many pages' offsets are kept before they are let go.
const inspectorNavLimit = 256

// inspectorNavPage names the page shown: a tab about the project alone, and a tab
// about components with what is selected.
func (e *Editor) inspectorNavPage() string {
	tab := cmp.Or(e.inspectorTab, "Properties")
	if _, added := e.addedInspectorPage(tab); added {
		return tab
	}
	switch tab {
	case "Project", "Logic", "Database", "History", "Analysis":
		return tab
	}
	return tab + "|" + strings.Join(e.Document.SelectedIDs(), ",")
}

// inspectorNavKind is the page's tab and the type of its one component: pages of one
// kind are laid out alike. It is empty for any other page.
func (e *Editor) inspectorNavKind() string {
	node := e.Document.Node(e.Document.Selected)
	if node == nil || len(e.Document.SelectedIDs()) > 1 || !strings.Contains(e.inspectorNavPage(), "|") {
		return ""
	}
	return cmp.Or(e.inspectorTab, "Properties") + "|" + node.Type
}

// leaveInspectorPage keeps the page's offset before it is built again.
func (e *Editor) leaveInspectorPage() {
	nav := &e.inspectorState.nav
	if nav.page == "" {
		return
	}
	state, err := e.UI.ScrollState(inspectorBody)
	if err != nil {
		return
	}
	if nav.offsets == nil || len(nav.offsets) >= inspectorNavLimit {
		nav.offsets = map[string]float64{}
	}
	nav.offsets[nav.page] = state.Offset.Y
}

// enterInspectorPage shows a page that a press chose as it was last left.
func (e *Editor) enterInspectorPage() {
	nav := &e.inspectorState.nav
	page, kind := e.inspectorNavPage(), e.inspectorNavKind()
	byTab := nav.byTab
	target := e.pointerSelectionTarget
	pointed := target != "" && target != nav.pointed && slices.Contains(e.Document.SelectedIDs(), target)
	nav.byTab, nav.pointed = false, target
	if page == nav.page {
		return
	}
	first, alike := nav.page == "", kind != "" && kind == nav.kind
	nav.page, nav.kind = page, kind
	if first || !byTab && (!pointed || alike) {
		return // chosen from the keyboard, or laid out like the last: the offset stays
	}
	offset := nav.offsets[page]
	if byTab {
		offset = 0
	}
	state, err := e.UI.ScrollState(inspectorBody)
	if err != nil || state.Offset.Y == offset {
		return
	}
	if offset > 0 {
		// The page has no height to scroll to until it is laid out.
		e.reportBuild(e.UI.Layout(e.bounds))
	}
	e.reportBuild(e.UI.ScrollTo(inspectorBody, state.Offset.X, offset))
}
