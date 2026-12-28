package constructor

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// The Editor panel's documents. Each file or method opened has a tab along the panel's
// head; opening one already open goes to its tab. Leaving a tab keeps its text, saved or
// not, and its caret, and coming back follows anything changed on disk that was not
// edited here. With nothing open the panel says how to open something.

// codeTab is an open document: the one showing is e.code.panel, and its text is the
// field's; the others keep theirs here until they show again.
type codeTab struct {
	panel *codePanel
	text  string
	caret int
}

const (
	codeSplash   = "code:splash"
	codeTabIDs   = "code:tab:"
	codeTabClose = 22. // the end of a tab that closes it
	codeTabMax   = 220.
	codeTabMin   = 64.
)

func (t *codeTab) dirty() bool { return t.text != t.panel.shown }

// key is what makes two openings the same document.
func (p *codePanel) key() string {
	if p.file {
		return "file:" + filepath.Clean(p.method.File)
	}
	return "method:" + p.view + "\x00" + strings.ToLower(p.name)
}

// label is the tab's: the file's name, or the method's.
func (p *codePanel) label() string {
	if p.file {
		return filepath.Base(p.method.File)
	}
	return p.name
}

func (cs *codeState) tabIndex(key string) int {
	for i, t := range cs.tabs {
		if t.panel.key() == key {
			return i
		}
	}
	return -1
}

// activeTab is the tab showing, or nil.
func (cs *codeState) activeTab() *codeTab {
	if cs.panel == nil || cs.active < 0 || cs.active >= len(cs.tabs) {
		return nil
	}
	return cs.tabs[cs.active]
}

// stash keeps the showing document's text and caret in its tab, and takes its
// parts down: another tab is about to show.
func (cs *codeState) stash() {
	e := cs.e
	if cs.panel == nil {
		return
	}
	if t := cs.activeTab(); t != nil {
		t.panel = cs.panel
		if source := e.widgets[codeSource]; source != nil {
			t.text = source.Text
		}
		if _, caret, ok := e.UI.Selection(codeSource); ok {
			t.caret = caret
		}
	}
	e.unmountCode()
}

// showTab mounts a tab's document, with the text it was left with.
func (e *Editor) showTab(i, caret int) {
	t := e.code.tabs[i]
	e.code.active, e.code.panel = i, t.panel
	e.ShowStage(stageCode)
	e.report(e.mountCode())
	if source := e.widgets[codeSource]; source != nil && t.text != source.Text {
		source.Text = t.text
		e.debug.syncCodeMarks()
	}
	e.report(e.UI.SetSelection(codeSource, caret, caret))
	e.syncCodeTabs()
}

// activateTab goes to an open tab, as a click on it does.
func (e *Editor) activateTab(i int) {
	if i < 0 || i >= len(e.code.tabs) {
		return
	}
	if i == e.code.active && e.code.panel != nil {
		e.report(e.UI.Focus(codeSource))
		return
	}
	e.code.stash()
	e.showTab(i, e.code.tabs[i].caret)
	e.syncCodePanel() // what changed on disk while it was away
	e.report(e.UI.Focus(codeSource))
	e.Status = e.code.panel.title()
}

// closeTab closes a tab, warning once about unsaved text as Close does.
func (cs *codeState) closeTab(i int) {
	e := cs.e
	if i < 0 || i >= len(cs.tabs) {
		return
	}
	if i != cs.active {
		t := cs.tabs[i]
		warning := "Close\x00" + t.text
		if t.dirty() && t.panel.warned != warning {
			t.panel.warned = warning
			e.activateTab(i)
			e.setCodeMessage(fmt.Sprintf("%s has unsaved changes. Save them, or close it again to discard them.", t.panel.label()))
			return
		}
		cs.tabs = append(cs.tabs[:i], cs.tabs[i+1:]...)
		if i < cs.active {
			cs.active--
		}
		e.syncCodeTabs()
		e.resizeContents()
		e.geometryDirty = true
		return
	}
	cs.requestClose()
}

// syncCodeTabs makes the tab strip the open tabs, and names the panel for the showing one.
func (e *Editor) syncCodeTabs() {
	title := "Editor"
	if e.code.panel != nil {
		title = e.code.panel.label()
	}
	if e.Workspace != nil {
		e.reportBuild(e.Workspace.SetTitle(codePanelID, title))
	}
	if splash := e.widgets[codeSplash]; splash != nil {
		splash.Hidden = e.code.panel != nil
		if b, ok := e.Workspace.ContentBounds(codePanelID); ok {
			splash.Bounds = fluidui.Rect{W: b.W, H: b.H}
		}
	}
	e.syncCodeHeaderName()
	if e.code.panel == nil {
		return
	}
	host := e.Workspace.ContentID(codePanelID)
	header := e.codeHeader()
	if header != "" {
		host = header
		if e.widgets[codeHeaderSpace] == nil {
			// between the tabs and the file's commands, which keep to the strip's end
			space := &fluidui.Widget{ID: codeHeaderSpace, Parent: header, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(1), Order: 1999}}
			e.reportBuild(e.add(space))
		}
	}
	for i := range max(len(e.code.tabs), len(e.code.tabIDs)) {
		id := fmt.Sprintf("%s%d", codeTabIDs, i)
		if i >= len(e.code.tabs) {
			delete(e.widgets, id)
			e.report(e.UI.Remove(id))
			continue
		}
		t := e.code.tabs[i]
		if i == e.code.active {
			t.panel = e.code.panel
		}
		if w := e.widgets[id]; w != nil {
			w.Text, w.Tooltip = t.panel.label(), t.panel.title()
			if w.Flex != nil {
				w.Flex.Basis = fluidui.Px(e.codeTabWidth(t))
			}
			continue
		}
		index := i
		w := &fluidui.Widget{ID: id, Parent: host, Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, Text: t.panel.label(), Tooltip: t.panel.title(), PaintControl: e.code.paintTab(index), OnEvent: func(ev fluidui.Event) {
			if ev.Type != fluidui.Click {
				return
			}
			if b, ok := e.UI.Bounds(id); ok {
				if x, _ := e.UI.PointerPosition(); x >= b.X+b.W-codeTabClose {
					e.code.closeTab(index)
					return
				}
			}
			e.activateTab(index)
		}}
		if header != "" {
			// a row of the strip's: each tab its own width, giving way as they crowd
			w.Flex = &fluidui.FlexStyle{Basis: fluidui.Px(e.codeTabWidth(t)), Shrink: 1, MinWidth: fluidui.Px(codeTabMin), Height: fluidui.Px(26), Order: i}
		}
		e.reportBuild(e.add(w))
	}
	e.code.tabIDs = e.code.tabIDs[:0]
	for i := range e.code.tabs {
		e.code.tabIDs = append(e.code.tabIDs, fmt.Sprintf("%s%d", codeTabIDs, i))
	}
}

// layoutTabs places the tabs from left to right up to limit, sharing the room when
// there is too little for all of them at their own widths.
func (cs *codeState) layoutTabs(left, limit float64) {
	e := cs.e
	widths := make([]float64, len(cs.tabs))
	total := 0.
	for i, t := range cs.tabs {
		widths[i] = e.codeTabWidth(t)
		total += widths[i]
	}
	if room := limit - left; total > room && total > 0 {
		for i := range widths {
			widths[i] = max(codeTabMin, widths[i]*room/total)
		}
	}
	x := left
	for i := range cs.tabs {
		if w := e.widgets[fmt.Sprintf("%s%d", codeTabIDs, i)]; w != nil {
			w.Bounds = fluidui.Rect{X: x, Y: 4, W: widths[i], H: codeHeaderHeight - 4}
			w.Hidden = x+widths[i] > limit+.5 && i != cs.active
		}
		x += widths[i]
	}
}

func (cs *codeState) paintTab(i int) func(*fluidui.Renderer, *fluidui.Widget, fluidui.ControlState) bool {
	closeIcon, _ := lucide.Lookup("x")
	fileIcon, _ := lucide.Lookup("file-code")
	return func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		if i >= len(cs.tabs) {
			return true
		}
		t := cs.tabs[i]
		active := i == cs.active
		dirty := t.dirty()
		if active {
			dirty = cs.dirty()
		}
		b := w.Bounds
		th := r.Theme
		// A pill that stands apart, as the panels' own tabs are: the chosen one raised
		// and ringed, in the brand's gradient where the look has it.
		pill := fluidui.Rect{X: b.X + .5, Y: b.Y + .5, W: b.W - 1, H: b.H - 1}
		const corner = 7
		ink := th.MutedForeground
		switch {
		case active:
			r.Fill(pill, corner, mixInk(th.Card, th.Ring, .16))
			r.Border(pill, corner, 1, mixInk(th.Ring, th.Border, .35))
			ink = th.Foreground
		case s.Hovered:
			r.Fill(pill, corner, mixInk(th.Card, th.Secondary, .55))
			r.Border(pill, corner, 1, mixInk(th.Border, th.Background, .35))
			ink = th.Foreground
		}
		icon := fluidui.Rect{X: b.X + 8, Y: b.Y + b.H/2 - 7, W: 14, H: 14}
		_ = r.DrawIcon(icon, fileIcon, fluidui.IconOptions{Color: ink})
		text := fluidui.Rect{X: icon.X + 20, Y: b.Y, W: max(0, b.W-20-8-codeTabClose), H: b.H}
		weight := 500
		if active {
			weight = 600
		}
		r.DrawIconLabel(text, t.panel.label(), fluidui.IconSlots{}, fluidui.TextProps{Size: 12, Weight: weight, Truncate: true}, ink)
		mark := fluidui.Rect{X: b.X + b.W - codeTabClose + 4, Y: b.Y + b.H/2 - 7, W: 14, H: 14}
		switch {
		case s.Hovered || (active && !dirty):
			_ = r.DrawIcon(mark, closeIcon, fluidui.IconOptions{Color: ink})
		case dirty:
			r.Fill(fluidui.Rect{X: mark.X + 3, Y: mark.Y + 3, W: 8, H: 8}, 4, th.Primary)
		}
		return true
	}
}

// mountCodeSplash is what the panel shows with nothing open: how to open something.
func (e *Editor) mountCodeSplash() error {
	splash := &fluidui.Widget{ID: codeSplash, Parent: e.Workspace.ContentID(codePanelID), Kind: fluidui.CustomKind, Paint: e.code.paintSplash}
	splash = fluidui.Element{Widget: splash}.WithBeforeLayout(func(*fluidui.UI, *fluidui.Widget) {
		if b, ok := e.Workspace.ContentBounds(codePanelID); ok {
			splash.Bounds = fluidui.Rect{W: b.W, H: b.H}
		}
	}).Widget
	return e.add(splash)
}

func (cs *codeState) paintSplash(r *fluidui.Renderer, b fluidui.Rect) {
	e := cs.e
	if cs.panel != nil {
		return
	}
	th := r.Theme
	r.Fill(b, 0, th.Background)
	lines := []struct{ keys, text string }{
		{"Double-click", "a file in Files to open it in a tab"},
		{"Edit code", "on an action in Design opens its method"},
		{keyName(fluidui.KeyS), "saves"},
		{keyName(fluidui.KeyF), "finds in the file"},
		{"F9", "sets a breakpoint on the caret's line"},
		{"F5", "debugs the app"},
	}
	const row, keyWidth, width = 26., 120., 420.
	height := 64 + float64(len(lines))*row
	top := b.Y + max(16, (b.H-height)/2)
	left := b.X + max(16, (b.W-width)/2)
	icon, _ := lucide.Lookup("files")
	ink := th.MutedForeground
	if e.branded() {
		ink = walesViolet
	}
	_ = r.DrawIcon(fluidui.Rect{X: left, Y: top, W: 28, H: 28}, icon, fluidui.IconOptions{Color: ink})
	r.DrawIconLabel(fluidui.Rect{X: left + 40, Y: top, W: width - 40, H: 28}, "No file open", fluidui.IconSlots{}, fluidui.TextProps{Size: 16, Weight: 600}, th.Foreground)
	y := top + 52
	for _, line := range lines {
		chip := fluidui.Rect{X: left, Y: y + 2, W: keyWidth - 12, H: row - 6}
		r.Fill(chip, th.Corner(fluidui.RadiusSM), th.Muted)
		r.DrawIconLabel(fluidui.Rect{X: chip.X + 8, Y: chip.Y, W: chip.W - 16, H: chip.H}, line.keys, fluidui.IconSlots{}, fluidui.TextProps{Size: 11, Weight: 600, Align: fluidui.TextAlignCenter, Truncate: true}, th.Foreground)
		r.DrawIconLabel(fluidui.Rect{X: left + keyWidth, Y: y, W: width - keyWidth, H: row}, line.text, fluidui.IconSlots{}, fluidui.TextProps{Size: 12, Truncate: true}, th.MutedForeground)
		y += row
	}
}

// dirtyTabs are the tabs not showing whose text has not been saved.
func (cs *codeState) dirtyTabs() []int {
	var dirty []int
	for i, t := range cs.tabs {
		if i != cs.active && t.dirty() {
			dirty = append(dirty, i)
		}
	}
	return dirty
}

const codeHeaderSpace = "code:header:space"

// codeTabWidth is a tab's own width, for its name, its icon and its close button.
func (e *Editor) codeTabWidth(t *codeTab) float64 {
	return min(codeTabMax, e.naturalWidth(fluidui.ButtonKind, t.panel.label())+codeTabClose+4)
}

// codeHeader is the editor panel's row in its strip, where its tabs are, or "" when the
// workspace has none for it.
func (e *Editor) codeHeader() string {
	if e.Workspace == nil {
		return ""
	}
	return e.Workspace.HeaderID(codePanelID)
}

// headerButton makes a text button a small icon one in a panel's header row, saying
// what it does on hover.
func (e *Editor) headerButton(w *fluidui.Widget, header string, order int) {
	icons := map[string]string{codeFile: "file-pen", codeOpen: "external-link", codeInstall: "download"}
	w.Parent, w.Tooltip, w.Variant = header, w.Text, fluidui.Ghost
	if icon, ok := lucide.Lookup(icons[w.ID]); ok {
		w.Icons = fluidui.IconSlots{Leading: icon}
		w.Text = ""
	}
	w.Flex = &fluidui.FlexStyle{Width: fluidui.Px(26), Height: fluidui.Px(26), NoShrink: true, Order: order}
}

const codeHeaderName = "code:header:name"

// syncCodeHeaderName names the editor in its header while it has no file open, when the
// header has no tab to say what it is.
func (e *Editor) syncCodeHeaderName() {
	header := e.codeHeader()
	if header == "" {
		return
	}
	name := e.widgets[codeHeaderName]
	if name == nil {
		icon, _ := lucide.Lookup("file-code")
		name = &fluidui.Widget{ID: codeHeaderName, Parent: header, Kind: fluidui.CustomKind, Flex: &fluidui.FlexStyle{Width: fluidui.Px(90), Height: fluidui.Px(26), NoShrink: true, Order: -1},
			Paint: func(r *fluidui.Renderer, b fluidui.Rect) {
				r.DrawIconLabel(fluidui.Rect{X: b.X + 8, Y: b.Y, W: b.W - 8, H: b.H}, "Editor", fluidui.IconSlots{Leading: icon}, fluidui.TextProps{Size: 12, Weight: 600}, r.Theme.Foreground)
			}}
		e.reportBuild(e.add(name))
	}
	name.Hidden = e.code.panel != nil
}
