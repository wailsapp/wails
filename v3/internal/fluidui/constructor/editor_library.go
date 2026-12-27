package constructor

import (
	"cmp"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"image/color"
	"slices"
	"strings"
	"unicode"
)

const (
	searchClear      = "editor:search-clear"
	searchClearSize  = 24
	paletteGap       = 6
	paletteRowHeight = 40
)

const (
	paletteCell = "palette:cell:"
	// A row of the Library is palette: and its type. Anything else there has a second
	// colon, which no component's name can have, so a project's own component can be
	// called anything without meeting one of them.
	paletteNewComponent = "palette:action:new-component"
	paletteEmpty        = "palette:note:empty"
	libraryEdit         = "edit"
	libraryClone        = "clone"
	libraryDelete       = "delete"
)

func (e *Editor) buildLibrary() error {
	parent := e.Workspace.ContentID("library")
	width := e.panelWidth("library")
	e.paletteShape = paletteShape{measured: e.UI.MeasureWidget != nil}
	if err := e.mountLibrarySearch(parent, width); err != nil {
		return err
	}
	e.layoutLibraryHead(width)
	clear := e.widgets[searchClear]
	clear.Bounds.X, clear.Hidden = 12+width-searchClearSize-4, e.filter == ""
	root := &fluidui.Widget{ID: "editor:library", Parent: parent, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{Y: 50 + e.libraryShift()}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100)}}
	var children []*fluidui.Widget
	var height float64
	if err := e.mountLayers(parent); err != nil {
		return err
	}
	if e.libraryTab == "Layers" {
		e.syncLayers()
	} else {
		children, height = e.paletteWidgets(root.ID, width)
	}
	e.paletteBuilt = e.paletteKey()
	for _, w := range children {
		if w.Parent != root.ID {
			continue
		}
		w.Flex.Left = fluidui.Px(12)
		w.Flex.Right = fluidui.Px(12)
		w.Flex.Width = fluidui.Length{}
	}
	root.Flex.Height = fluidui.Px(max(height, 1))
	focus := e.focusedID()
	if err := e.UI.Replace(root.ID, append([]*fluidui.Widget{root}, children...)...); err != nil {
		return err
	}
	if strings.HasPrefix(focus, "palette:") {
		e.UI.RestoreFocus(focus)
	}
	if b, ok := e.Workspace.ContentBounds("library"); ok {
		e.layoutLayers(b.W, b.H)
	}
	return nil
}

const (
	libraryTabTrack    = "editor:library-tab-track"
	segmentTrackHeight = 34.
	segmentTrackInset  = 2. // between the track's edge and a segment
)

var libraryTabs = []string{"Components", "Layers"}

// libraryTabBounds is one of the Library's two tabs, each half of the track.
func libraryTabBounds(i int, width float64) fluidui.Rect {
	each := (width - 2*segmentTrackInset - segmentTrackInset) / float64(len(libraryTabs))
	return fluidui.Rect{X: 12 + segmentTrackInset + float64(i)*(each+segmentTrackInset), Y: 6 + segmentTrackInset, W: each, H: segmentTrackHeight - 2*segmentTrackInset}
}

// layoutLibraryHead fits the Library's tabs and search to the panel's width.
func (e *Editor) layoutLibraryHead(width float64) {
	if search := e.widgets["editor:search"]; search != nil {
		search.Bounds.W = width
	}
	if track := e.widgets[libraryTabTrack]; track != nil {
		track.Bounds.W = width
	}
	for i, label := range libraryTabs {
		if tab := e.widgets["editor:tab:"+label]; tab != nil {
			tab.Bounds = libraryTabBounds(i, width)
		}
	}
}

// paintSegmentTrack is the well behind tabs that switch what a panel shows. The chosen
// one is raised on it, so the choice is told from an ordinary button.
func paintSegmentTrack(r *fluidui.Renderer, b fluidui.Rect) {
	t := r.Theme
	radius := t.Corner(fluidui.RadiusMD) + segmentTrackInset
	// The colour of the strip the panels' own tabs stand on, so that both kinds of tab
	// are raised from the same thing.
	fill := mixInk(t.Background, t.Foreground, .045)
	if t.Dark {
		fill = mixInk(t.Background, color.NRGBA{A: 255}, .16)
	}
	r.Fill(b, radius, fill)
	r.Border(b, radius, 1, mixInk(t.Border, t.Background, .45))
}

func (e *Editor) mountLibrarySearch(parent string, width float64) error {
	if e.widgets["editor:search"] != nil {
		return nil
	}
	shift := e.libraryShift()
	if shift == 0 {
		// What the Library shows is chosen in its header.
		if err := e.mountPanelViews("library", []panelView{{"Components", "Components", "blocks"}, {"Layers", "Layers", "layers"}}, cmp.Or(e.libraryTab, "Components"), e.showLibraryTab); err != nil {
			return err
		}
		return e.mountLibrarySearchField(parent, width, shift)
	}
	// The two share a track, as the stages do, and each has half of it: a lone raised box
	// beside bare text read as a button and a caption.
	if err := e.add(&fluidui.Widget{ID: libraryTabTrack, Parent: parent, Kind: fluidui.CustomKind, Bounds: fluidui.Rect{X: 12, Y: 6, W: width, H: segmentTrackHeight}, Paint: paintSegmentTrack}); err != nil {
		return err
	}
	for i, label := range libraryTabs {
		if err := e.add(&fluidui.Widget{ID: "editor:tab:" + label, Parent: parent, Kind: fluidui.TabKind, Group: "editor:library-tabs", Choice: label, Checked: e.libraryTab == label || e.libraryTab == "" && i == 0, Text: label, Variant: fluidui.Line, Bounds: libraryTabBounds(i, width), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				e.showLibraryTab(label)
			}
		}}); err != nil {
			return err
		}
	}
	return e.mountLibrarySearchField(parent, width, shift)
}

// libraryShift is how far the Library's tabs push its search down: none when what it
// shows is chosen in its header.
func (e *Editor) libraryShift() float64 {
	if e.Workspace != nil && e.Workspace.HeaderID("library") != "" {
		return 0
	}
	return 40
}

func (e *Editor) mountLibrarySearchField(parent string, width, shift float64) error {
	searchName := "Search components"
	if err := e.add(&fluidui.Widget{ID: "editor:search", Parent: parent, Kind: fluidui.InputKind, Placeholder: "Search components", Bounds: fluidui.Rect{X: 12, Y: 6 + shift, W: width, H: 32}, Accessibility: &fluidui.AccessibilityOptions{Label: &searchName}, OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			e.filter = fmt.Sprint(ev.Value)
			e.libraryDirty = true
		}
	}}); err != nil {
		return err
	}
	return e.add(&fluidui.Widget{ID: searchClear, Parent: parent, Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.X}, Tooltip: "Clear the search", Hidden: true, Bounds: fluidui.Rect{X: 12 + width - searchClearSize - 4, Y: 10 + shift, W: searchClearSize, H: searchClearSize}, OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			e.filter, e.widgets["editor:search"].Text = "", ""
			e.libraryDirty = true
			e.reportBuild(e.UI.Focus("editor:search"))
		}
	}})
}

// showLibraryTab swaps in the tab's own search, because a filter written for one
// list means nothing in the other.
func (e *Editor) showLibraryTab(label string) {
	if e.libraryFilters == nil {
		e.libraryFilters = map[string]string{}
	}
	e.libraryFilters[cmp.Or(e.libraryTab, "Components")] = e.filter
	e.libraryTab, e.filter = label, e.libraryFilters[label]
	e.libraryDirty = true
	e.choosePanelView("library", label)
	if search := e.widgets["editor:search"]; search != nil {
		search.Placeholder = "Search " + strings.ToLower(label)
		search.Text = e.filter
	}
}

func (e *Editor) matchesFilter(text string) bool {
	return strings.Contains(strings.ToLower(text), strings.ToLower(e.filter))
}

// contentSpec finds the property holding what a control says, among those offered.
func contentSpec(props []viewdoc.PropertySpec) (viewdoc.PropertySpec, bool) {
	for _, key := range []string{"label", "text", "title"} {
		i := slices.IndexFunc(props, func(p viewdoc.PropertySpec) bool {
			return p.Key == key && (p.Type == "string" || p.Type == "text")
		})
		if i >= 0 {
			return props[i], true
		}
	}
	return viewdoc.PropertySpec{}, false
}

// nodeContent is what a control says, on one line.
func (e *Editor) nodeContent(n *viewdoc.Node) string {
	field, ok := contentSpec(e.offeredProps(n.Type))
	if !ok {
		return ""
	}
	text, _ := n.Props[field.Key].(string)
	return strings.Join(strings.Fields(text), " ")
}

func (e *Editor) paletteWidgets(parent string, width float64) ([]*fluidui.Widget, float64) {
	var widgets []*fluidui.Widget
	y := 0.0
	if viewdoc.IsViewFile(e.Path) && e.start == nil && e.stage != stageComponent {
		widgets = append(widgets, &fluidui.Widget{ID: paletteNewComponent, Parent: parent, Kind: fluidui.ButtonKind, Text: "New component…", Icons: fluidui.IconSlots{Leading: lucide.Plus}, Variant: fluidui.Outline, Flex: absolute(0, 0, width, 34), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.showComponentWizard()
			}
		}})
		y = 44
	}
	search := strings.ToLower(strings.TrimSpace(e.filter))
	offered := e.paletteMatches(search)
	type section struct {
		key, label string
		icon       lucide.Icon
		specs      []viewdoc.ComponentSpec
	}
	var sections []section
	for _, category := range []struct {
		key, label string
		icon       lucide.Icon
	}{{"project", "Project", lucide.Puzzle}, {"layout", "Layout", lucide.LayoutTemplate}, {"text", "Text", lucide.Type}, {"inputs", "Inputs", lucide.SquarePen}, {"display", "Display", lucide.Image}, {"wails", "Wails", lucide.Zap}} {
		var specs []viewdoc.ComponentSpec
		for _, spec := range offered {
			if spec.Category == category.key {
				specs = append(specs, spec)
			}
		}
		if len(specs) > 0 {
			sections = append(sections, section{category.key, category.label, category.icon, specs})
		}
	}
	// The section with the best match leads, and the rest keep their usual order.
	slices.SortStableFunc(sections, func(a, b section) int { return searchRank(a.specs[0], search) - searchRank(b.specs[0], search) })
	for _, s := range sections {
		section, height := e.paletteSection(parent, s.key, s.label, s.icon, s.specs, width, y)
		widgets = append(widgets, section...)
		y += height + 10
	}
	if len(sections) == 0 {
		widgets = append(widgets, &fluidui.Widget{ID: paletteEmpty, Parent: parent, Kind: fluidui.TextKind, Text: "No components match", Size: 12, Flex: absolute(0, y, width, 36)})
		y += 36
	}
	return widgets, y
}

// How well a component matches a search, best first. A name is what a person is
// looking for. A description is read only when no name matched, and then for whole
// words: otherwise "button" finds everything that mentions one.
const (
	searchExact = iota
	searchStart
	searchWord
	searchName
	searchDescribed
	searchMissed
)

// searchRank expects a lower-case search.
func searchRank(spec viewdoc.ComponentSpec, search string) int {
	if search == "" {
		return searchExact
	}
	label, kind := strings.ToLower(spec.Label), strings.ToLower(spec.Type)
	switch {
	case label == search || kind == search:
		return searchExact
	case strings.HasPrefix(label, search) || strings.HasPrefix(kind, search):
		return searchStart
	case slices.ContainsFunc(strings.Fields(label), func(word string) bool { return strings.HasPrefix(word, search) }):
		return searchWord
	case strings.Contains(label, search) || strings.Contains(kind, search) || strings.ToLower(spec.Category) == search:
		return searchName
	case slices.ContainsFunc(strings.FieldsFunc(strings.ToLower(spec.Description), notWordRune), func(word string) bool { return word == search }):
		return searchDescribed
	}
	return searchMissed
}

func notWordRune(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }

// paletteMatches is what the Library offers for a search, best first.
func (e *Editor) paletteMatches(search string) []viewdoc.ComponentSpec {
	var named, described []viewdoc.ComponentSpec
	for _, spec := range viewdoc.Components() {
		if spec.RootOnly || viewdoc.IsViewFile(e.Path) && !spec.Runtime || e.editingComponent(spec.Type) {
			continue
		}
		switch rank := searchRank(spec, search); {
		case rank < searchDescribed:
			named = append(named, spec)
		case rank == searchDescribed:
			described = append(described, spec)
		}
	}
	if len(named) == 0 {
		return described
	}
	slices.SortStableFunc(named, func(a, b viewdoc.ComponentSpec) int { return searchRank(a, search) - searchRank(b, search) })
	return named
}

// paletteRows packs components into rows of two, and a label that would be cut off
// in half the width takes a row of its own. It answers how many there are in each.
// paletteShape is how the Library's components were paired into rows, and with what
// measure, so that a panel made wider or narrower, or text measured for the first time,
// pairs them again: the first build comes before the panel has its width.
type paletteShape struct {
	measured bool
	sections [][]viewdoc.ComponentSpec
	rows     string
}

// paletteReshaped is whether the Library's rows would pair differently now.
func (e *Editor) paletteReshaped() bool {
	if (e.UI.MeasureWidget != nil) != e.paletteShape.measured {
		return true
	}
	width, rows := e.panelWidth("library"), ""
	for _, specs := range e.paletteShape.sections {
		rows += fmt.Sprint(e.paletteRows(specs, width))
	}
	return rows != e.paletteShape.rows
}

func (e *Editor) paletteRows(specs []viewdoc.ComponentSpec, width float64) []int {
	columns := e.paletteColumns(width)
	var rows []int
	for i := 0; i < len(specs); i += columns {
		rows = append(rows, min(columns, len(specs)-i))
	}
	return rows
}

// paletteMinCell is the narrowest a Library cell is let be: an icon and a short word.
const paletteMinCell = 96.

// paletteColumns is how many equal columns the Library's components sit in: two when
// the panel has room for two cells, so that every section is the same even grid at any
// width. A label longer than its cell is cut; the row's card says it in full.
func (e *Editor) paletteColumns(width float64) int {
	if (width-paletteGap)/2 >= paletteMinCell {
		return 2
	}
	return 1
}

func (e *Editor) paletteSection(parent, category, label string, icon lucide.Icon, specs []viewdoc.ComponentSpec, width, y float64) ([]*fluidui.Widget, float64) {
	id := "palette:section:" + category
	searching := strings.TrimSpace(e.filter) != ""
	open := searching || !e.paletteFolded[category]
	height := 32.0
	rows := e.paletteRows(specs, width)
	e.paletteShape.sections = append(e.paletteShape.sections, specs)
	e.paletteShape.rows += fmt.Sprint(rows)
	if open {
		height += float64(len(rows))*46 + 4
	}
	root := &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.CollapsibleKind, Open: open, Flex: absolute(0, y, width, height), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.OpenChange && !searching {
			if e.paletteFolded == nil {
				e.paletteFolded = map[string]bool{}
			}
			e.paletteFolded[category] = !ev.Value.(bool)
			e.libraryDirty = true
		}
	}}
	root.Flex.Direction = fluidui.Column
	root.Flex.Gap = 6
	chevron := lucide.ChevronDown
	if !open {
		chevron = lucide.ChevronRight
	}
	header := &fluidui.Widget{ID: "palette:category:" + category, Parent: id, Kind: fluidui.ButtonKind, Text: fmt.Sprintf("%s · %d", label, len(specs)), Icons: fluidui.IconSlots{Leading: icon, Trailing: chevron}, Variant: fluidui.Ghost, LabelStart: true, Tooltip: "Show or hide " + label, Flex: &fluidui.FlexStyle{Height: fluidui.Px(30), NoShrink: true}}
	if !searching {
		header.Trigger = id
	}
	content := id + ":content"
	widgets := []*fluidui.Widget{root, header, {ID: content, Parent: id, Kind: fluidui.CollapsibleContentKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6}}}
	return append(widgets, e.paletteGrid(content, specs, rows)...), height
}

func (e *Editor) paletteGrid(parent string, specs []viewdoc.ComponentSpec, rows []int) []*fluidui.Widget {
	var widgets []*fluidui.Widget
	index := 0
	for number, count := range rows {
		row := fmt.Sprintf("%s:row:%d", parent, number)
		widgets = append(widgets, &fluidui.Widget{ID: row, Parent: parent, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: paletteGap, Height: fluidui.Px(paletteRowHeight), NoShrink: true}})
		for _, spec := range specs[index : index+count] {
			cell := paletteCell + spec.Type
			region := &fluidui.Widget{ID: cell, Parent: row, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Height: fluidui.Px(paletteRowHeight), Grow: 1, Basis: fluidui.Px(0)}}
			if viewdoc.CurrentProjectComponents()[spec.Type] != nil {
				region.Kind, region.Options = fluidui.ContextMenuKind, componentMenu()
			}
			widgets = append(widgets, region, e.paletteButton(cell, spec), e.paletteInfo(cell, spec))
		}
		index += count
		if count < e.paletteColumns(e.panelWidth("library")) {
			widgets = append(widgets, &fluidui.Widget{ID: row + ":space", Parent: row, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0)}})
		}
	}
	return widgets
}

// componentMenu is a project component's menu in the Library. Built-in components have
// nothing to edit or delete, so their rows have none.
func componentMenu() []fluidui.SelectOption {
	return []fluidui.SelectOption{
		{Value: libraryEdit, Label: "Edit"},
		{Value: libraryClone, Label: "Clone…"},
		{Kind: fluidui.MenuSeparator},
		{Value: libraryDelete, Label: "Delete…", Variant: fluidui.Destructive},
	}
}

func (e *Editor) componentMenuAction(name, action string) {
	switch action {
	case libraryEdit:
		e.editComponentFile(name)
	case libraryClone:
		e.wizard.showClone(name)
	case libraryDelete:
		e.askToDeleteComponent(name)
	}
}

// paletteLabels are the shorter names a Library tile shows for the components whose own
// name is wider than half the panel (about 76 points at the tile's type size), so that no
// built-in name is cut. The hover card still gives the full name.
var paletteLabels = map[string]string{
	"Colour picker":    "Colours",
	"Context menu":     "Context",
	"Database form":    "Data form",
	"Dropdown menu":    "Dropdown",
	"Navigation menu":  "Nav menu",
	"One-time code":    "Code input",
	"Resizable panels": "Resizable",
	"Theme toggle":     "Theme",
	"Toggle group":     "Toggles",
	"Window controls":  "Controls",
}

func (e *Editor) paletteButton(row string, spec viewdoc.ComponentSpec) *fluidui.Widget {
	glyph, ok := lucide.Lookup(spec.Icon)
	if !ok {
		glyph = lucide.Box
	}
	return &fluidui.Widget{ID: "palette:" + spec.Type, Parent: row, Kind: fluidui.ButtonKind, Text: cmpOr(paletteLabels[spec.Label], spec.Label), Size: 12, Weight: 500, Icons: fluidui.IconSlots{Leading: glyph}, Variant: fluidui.Outline, LabelStart: true, Flex: &fluidui.FlexStyle{Height: fluidui.Px(paletteRowHeight), Grow: 1, Basis: fluidui.Px(0)}, Draggable: true, DragType: "constructor-component", DragData: spec.Type, OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			e.insert(spec.Type)
		}
	}}
}

func (e *Editor) insert(typeName string) {
	target := e.Document.Node(e.Document.Selected)
	for target != nil && !canHold(target, typeName) {
		target = e.Document.Parent(target.ID)
	}
	if target == nil {
		e.Status = "Select a compatible container for " + typeName
		return
	}
	_, err := e.Document.Add(target.ID, -1, typeName)
	e.report(err)
	if err == nil {
		e.inspectorDirty = true
	}
}

func (e *Editor) selectNode(id string) {
	if e.Document.Node(id) == nil {
		return
	}
	e.leaveProjectTab()
	if len(e.Document.SelectedIDs()) == 1 && e.Document.Selected == id {
		return
	}
	e.Document.Select(id, false)
	e.revealNode(id)
	e.inspectorDirty = true
}

// leaveProjectTab shows the control just chosen: nothing on the Project tab is about
// it, so staying there looks as if the choice did nothing.
func (e *Editor) leaveProjectTab() {
	if e.inspectorTab == "Project" {
		e.inspectorTab = "Properties"
		e.inspectorDirty = true
	}
}

func (e *Editor) selectNodeWithModifiers(id string, mods fluidui.Modifiers) {
	e.leaveProjectTab()
	additive := mods.Meta || mods.Control || mods.Shift
	ids := e.Document.SelectedIDs()
	e.pointerSelectionPreserve = !additive && len(ids) > 1 && slices.Contains(ids, id)
	if !e.pointerSelectionPreserve {
		e.Document.Select(id, additive)
	}
	e.pointerSelectionTarget, e.pointerSelectionPending = id, true
}

func (e *Editor) selectionDragData(id string) []string {
	ids := e.Document.SelectedIDs()
	if len(ids) > 1 && slices.Contains(ids, id) {
		return slices.Clone(ids)
	}
	return []string{id}
}

func (e *Editor) contextOptions(id string) []fluidui.SelectOption {
	if e.inGroup(id) {
		return e.groupOptions()
	}
	root := e.Document.Parent(id) == nil
	locked := e.Document.IsLocked(id)
	component := fluidui.SelectOption{Value: quickComponent, Label: "Make component…", Disabled: root || !e.componentsAvailable() || e.stage == stageComponent}
	var edit []fluidui.SelectOption
	if node := e.Document.Node(id); node != nil && viewdoc.CurrentProjectComponents()[node.Type] != nil {
		edit = []fluidui.SelectOption{{Value: editComponentAction, Label: "Edit component"}}
	}
	return append(append(e.quickOptions(id), edit...), []fluidui.SelectOption{{Value: "properties", Label: "Edit properties"}, {Value: "cut", Label: "Cut", Disabled: root || locked || hasLockedNode(e.Document.Node(id))}, {Value: "copy", Label: "Copy", Disabled: root}, {Value: "paste", Label: "Paste", Disabled: !e.canPaste()}, {Value: "duplicate", Label: "Duplicate", Disabled: root || locked}, component, {Value: "up", Label: "Move earlier", Disabled: root || locked}, {Value: "down", Label: "Move later", Disabled: root || locked}, {Kind: fluidui.MenuSeparator}, {Value: "delete", Label: "Delete", Disabled: root || locked, Variant: fluidui.Destructive}}...)
}

func (e *Editor) nodeEvent(id string, ev fluidui.Event) {
	switch ev.Type {
	case fluidui.Click:
		e.nodeClick(id, ev)
	case fluidui.Focus:
		// Pointer presses carry modifiers through OnPointer; focus alone does not
		// change selection because it arrives before that modifier-aware event.
	case fluidui.OpenChange:
		e.nodeMenuOpen(id, ev)
	case fluidui.DragOver, fluidui.DragEnter:
		e.nodeDragOver(id, ev)
	case fluidui.DragStart:
		e.pointerSelectionDragging = true
	case fluidui.DragLeave, fluidui.DragEnd:
		e.nodeDragEnd(ev)
	case fluidui.Drop:
		e.nodeDrop(id, ev)
	}
}

func (e *Editor) nodeClick(id string, ev fluidui.Event) {
	if action, ok := ev.Value.(string); ok && action != "" {
		e.contextAction(id, action)
		return
	}
	e.canvasClicked(ev)
	if e.pointerSelectionPending && e.pointerSelectionTarget == id {
		if e.pointerSelectionPreserve && !e.pointerSelectionDragging {
			e.Document.Select(id, false)
		}
		e.pointerSelectionPending, e.pointerSelectionPreserve = false, false
		e.inspectorDirty = true
		if slices.Contains(e.Document.SelectedIDs(), id) {
			e.revealNode(id)
		}
		return
	}
	e.selectNode(id)
}

func (e *Editor) nodeMenuOpen(id string, ev fluidui.Event) {
	open, _ := ev.Value.(bool)
	if open && (!e.pointerSelectionPending || e.pointerSelectionTarget != id) && !e.inGroup(id) {
		e.selectNode(id)
	}
}

func (e *Editor) nodeDragOver(id string, ev fluidui.Event) {
	d, ok := ev.Value.(fluidui.DragEvent)
	if ok {
		e.drop = e.intent(id, d)
		e.drop.over = id
		e.drop.layer = strings.HasPrefix(d.Target, "layer:")
		e.followReorder(id, d)
	}
}

func (e *Editor) nodeDragEnd(ev fluidui.Event) {
	e.drop = dropIntent{}
	if ev.Type == fluidui.DragEnd {
		e.endReorder()
		e.pointerSelectionPending, e.pointerSelectionPreserve = false, false
		e.pointerSelectionDragging = false
	}
}

func (e *Editor) nodeDrop(id string, ev fluidui.Event) {
	d, ok := ev.Value.(fluidui.DragEvent)
	if !ok {
		return
	}
	intent := e.intent(id, d)
	e.endReorder() // the document takes over from here, or nothing happened
	if !intent.valid {
		e.drop = dropIntent{}
		return
	}
	var err error
	if intent.beside != "" {
		if d.DataType == componentDrag {
			err = e.Document.PlaceBeside(intent.beside, intent.before, fmt.Sprint(d.Data), nil)
		} else {
			err = e.Document.PlaceBeside(intent.beside, intent.before, "", draggedNodeIDs(d.Data))
		}
	} else if d.DataType == componentDrag {
		_, err = e.Document.Add(intent.parent, intent.index, fmt.Sprint(d.Data))
	} else {
		ids := draggedNodeIDs(d.Data)
		switch len(ids) {
		case 1:
			err = e.Document.Move(ids[0], intent.parent, intent.index)
		case 0:
			err = fmt.Errorf("drag has no component data")
		default:
			err = e.Document.MoveMany(ids, intent.parent, intent.index)
		}
	}
	e.report(err)
	if err == nil {
		e.revealed = ""
		e.inspectorDirty = true
		if d.Target == canvasScroll {
			e.Status = "Placed at the end of the page"
		}
		if intent.beside != "" {
			e.Status = "Placed side by side in a new Row"
		}
	}
	e.drop = dropIntent{}
}

func (e *Editor) contextAction(id, action string) {
	ids := e.Document.SelectedIDs()
	if !slices.Contains(ids, id) {
		e.selectNode(id)
		ids = e.Document.SelectedIDs()
	}
	var err error
	if value, ok := strings.CutPrefix(action, alignAction); ok {
		e.report(e.alignSelected(ids, value))
		return
	}
	switch action {
	case editComponentAction:
		if node := e.Document.Node(id); node != nil {
			e.editComponentFile(node.Type)
		}
		return
	case "properties":
		e.inspectorTab = "Properties"
		err = e.Workspace.SetVisible("inspector", true)
		e.inspectorDirty = true
		e.report(e.UI.ScrollTo(inspectorBody, 0, 0))
	case "copy":
		e.copyComponents()
		return
	case "cut":
		e.cutComponents()
		return
	case "paste":
		e.pasteComponents()
		return
	case "duplicate":
		if len(ids) > 1 {
			_, err = e.Document.DuplicateMany(ids)
		} else {
			_, err = e.Document.Duplicate(id)
		}
	case "delete":
		if len(ids) > 1 {
			err = e.Document.RemoveMany(ids)
		} else {
			err = e.Document.Remove(id)
		}
	case "up", "down":
		p := e.Document.Parent(id)
		if p == nil {
			return
		}
		e.revealed = ""
		if len(ids) > 1 {
			first, last := selectionSiblingRange(p, ids)
			index := max(0, first-1)
			if action == "down" {
				index = min(len(p.Children), last+2)
			}
			err = e.Document.MoveMany(ids, p.ID, index)
		} else {
			index := childIndex(p, id)
			if action == "up" {
				index = max(0, index-1)
			} else {
				index = min(len(p.Children), index+2)
			}
			err = e.Document.Move(id, p.ID, index)
		}
	default:
		e.quickAction(id, action)
		return
	}
	e.report(err)
	e.inspectorDirty = true
}

func selectionSiblingRange(parent *viewdoc.Node, ids []string) (int, int) {
	first, last := -1, -1
	for index, child := range parent.Children {
		if slices.Contains(ids, child.ID) {
			if first < 0 {
				first = index
			}
			last = index
		}
	}
	return first, last
}
func childIndex(parent *viewdoc.Node, id string) int {
	for i, n := range parent.Children {
		if n.ID == id {
			return i
		}
	}
	return -1
}
