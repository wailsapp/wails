package constructor

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	codeFind         = "code:find"
	codeReplace      = "code:replace"
	codeFindCount    = "code:find-count"
	codeFindPrevious = "code:find-previous"
	codeFindNext     = "code:find-next"
	codeFindCase     = "code:find-case"
	codeReplaceOne   = "code:replace-one"
	codeReplaceAll   = "code:replace-all"
	codeFindClose    = "code:find-close"

	menuFind = "find"

	findRowHeight = 30
	findRowGap    = 6
	// findOneRow is the least a field may be for both to share a row.
	findOneRow = 150
)

// findWidgets are the bar's, in the order Tab goes through them.
var findWidgets = []string{codeFind, codeReplace, codeFindCount, codeFindPrevious, codeFindNext, codeFindCase, codeReplaceOne, codeReplaceAll, codeFindClose}

// findState is the code panel's search. It outlives a panel, so moving to another
// file keeps the bar and what it looks for.
type findState struct {
	open           bool
	query, replace string
	matchCase      bool
	text           string // the editor's text the matches were found in
	start, end     int    // the editor's selection when the current match was worked out
	stale          bool   // what is looked for changed since they were found
	matches        []fluidui.TextHighlight
	current        int    // the match the editor's selection is on, or -1
	replacing      bool   // the change to the text is the bar's own
	spoken         string // the count last announced
}

// canFind reports whether there is text to search: the Code stage with its editor open.
func (e *Editor) canFind() bool {
	return e.start == nil && e.stage == stageCode && e.code.panel != nil && e.widgets[codeSource] != nil
}

// findBar builds the bar's widgets, hidden until it is asked for.
func (e *Editor) findBar(host string) []*fluidui.Widget {
	f := &e.code.find
	hidden := !f.open
	field := func(id, label, text string, edited func(string)) *fluidui.Widget {
		return &fluidui.Widget{ID: id, Parent: host, Kind: fluidui.InputKind, Text: text, Placeholder: label, Size: 13, Hidden: hidden, Accessibility: &fluidui.AccessibilityOptions{Label: &label}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				edited(e.widgets[id].Text)
			}
		}}
	}
	button := func(id, text, label string, icon lucide.Icon, action func()) *fluidui.Widget {
		w := &fluidui.Widget{ID: id, Parent: host, Kind: fluidui.ButtonKind, Text: text, Variant: fluidui.Outline, Hidden: hidden, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				action()
			}
		}}
		if text == "" {
			w.Variant, w.Icons, w.Tooltip, w.Accessibility = fluidui.Ghost, fluidui.IconSlots{Leading: icon}, label, &fluidui.AccessibilityOptions{Label: &label}
		}
		return w
	}
	matchCase := "Match case"
	return []*fluidui.Widget{
		field(codeFind, "Find", f.query, func(text string) {
			f.query, f.stale = text, true
			e.syncFind(true)
		}),
		field(codeReplace, "Replace with", f.replace, func(text string) { f.replace = text }),
		{ID: codeFindCount, Parent: host, Kind: fluidui.TextKind, Size: 12, Hidden: hidden},
		button(codeFindPrevious, "", "Previous match", lucide.ChevronUp, func() { e.stepFind(false) }),
		button(codeFindNext, "", "Next match", lucide.ChevronDown, func() { e.stepFind(true) }),
		{ID: codeFindCase, Parent: host, Kind: fluidui.ToggleKind, Variant: fluidui.Outline, Checked: f.matchCase, Hidden: hidden, Icons: fluidui.IconSlots{Leading: lucide.CaseSensitive}, Tooltip: matchCase, Accessibility: &fluidui.AccessibilityOptions{Label: &matchCase}, OnEvent: func(ev fluidui.Event) {
			if on, ok := ev.Value.(bool); ok && ev.Type == fluidui.Change {
				f.matchCase, f.stale = on, true
				e.syncFind(true)
			}
		}},
		button(codeReplaceOne, "Replace", "", 0, e.replaceMatch),
		button(codeReplaceAll, "Replace All", "", 0, e.replaceMatches),
		button(codeFindClose, "", "Close find", lucide.X, func() { e.closeFind(true) }),
	}
}

// layoutFind places the bar under the panel's header and returns the height it
// takes from the text. Both fields share a row when the panel is wide enough.
func (e *Editor) layoutFind(b fluidui.Rect, top float64) float64 {
	if !e.code.find.open || e.widgets[codeFind] == nil {
		return 0
	}
	const gap, inset, icon, count = 6, 10, 30, 84
	place := func(id string, x, y, width float64) float64 {
		e.widgets[id].Bounds = fluidui.Rect{X: x, Y: y, W: max(0, width), H: findRowHeight}
		return x + width + gap
	}
	one, all := e.buttonWidth("Replace"), e.buttonWidth("Replace All")
	search := float64(count + 3*icon + 4*gap) // what follows the Find field
	room := b.W - 2*inset - icon - gap
	rows := 1.
	width := min(280, (room-search-one-all-3*gap)/2)
	if width < findOneRow {
		// In a panel too narrow for one row of its own, Find keeps a width to type in.
		rows, width = 2, max(80, min(360, room-search))
	}
	x := place(codeFind, inset, top, width)
	e.widgets[codeFindCount].Bounds = fluidui.Rect{X: x + 2, Y: top + 5, W: count - 2, H: 20}
	x += count + gap
	x = place(codeFindPrevious, x, top, icon)
	x = place(codeFindNext, x, top, icon)
	x = place(codeFindCase, x, top, icon)
	place(codeFindClose, b.W-inset-icon, top, icon)
	y := top
	if rows == 2 {
		x, y = inset, top+findRowHeight+findRowGap
	}
	x = place(codeReplace, x, y, width)
	x = place(codeReplaceOne, x, y, one)
	place(codeReplaceAll, x, y, all)
	return rows * (findRowHeight + findRowGap)
}

// openFind shows the bar with the caret in Find. One line selected in the editor
// is what to look for; otherwise it is what was looked for last.
func (e *Editor) openFind() {
	f := &e.code.find
	if seed := e.UI.SelectedText(codeSource); seed != "" && !strings.Contains(seed, "\n") {
		f.query = seed
		e.widgets[codeFind].Text = seed
	}
	if !f.open {
		f.open, f.spoken = true, ""
		for _, id := range findWidgets {
			e.widgets[id].Hidden = false
		}
		e.resizeContents()
		e.geometryDirty = true
	}
	e.closeCompletions() // its keys are the editor's, which loses the focus
	e.reportBuild(e.UI.Focus(codeFind))
	e.reportBuild(e.UI.SetSelection(codeFind, 0, len([]rune(f.query))))
	f.stale = true
	e.syncFind(true)
}

// closeFind puts the bar away. The current match is the editor's selection, so
// giving the editor the focus leaves the caret there.
func (e *Editor) closeFind(focus bool) {
	f := &e.code.find
	if !f.open {
		return
	}
	f.open, f.matches, f.current = false, nil, -1
	for _, id := range findWidgets {
		if w := e.widgets[id]; w != nil {
			w.Hidden = true
		}
	}
	if source := e.widgets[codeSource]; source != nil {
		source.TextHighlights = nil
		if focus {
			e.reportBuild(e.UI.Focus(codeSource))
		}
	}
	e.resizeContents()
	e.geometryDirty = true
}

// syncFind finds the matches again when the text or what is looked for has changed,
// whoever changed it: saving and loading replace the text without a Change. It also
// follows the editor's selection, which says which match is the current one. With
// move, the editor goes to the first match from where it is, as each letter typed
// into Find does.
func (e *Editor) syncFind(move bool) bool {
	f, source := &e.code.find, e.widgets[codeSource]
	if !f.open || source == nil {
		return false
	}
	start, end := e.findSelection()
	if f.stale || source.Text != f.text {
		f.stale, f.text = false, source.Text
		f.matches = findMatches(source.Text, f.query, f.matchCase)
	} else if start == f.start && end == f.end {
		return false
	}
	// A click or an arrow key moves the caret off a match without changing the text.
	f.start, f.end = start, end
	f.current = -1
	for i, match := range f.matches {
		if match.Start == start && match.End == end {
			f.current = i
		}
	}
	if move && f.current < 0 && len(f.matches) > 0 {
		e.goToMatch(e.matchFrom(start))
		return true
	}
	e.showFind()
	return true
}

func (e *Editor) findSelection() (start, end int) {
	anchor, caret, _ := e.UI.Selection(codeSource)
	return min(anchor, caret), max(anchor, caret)
}

// matchFrom is the first match at or after a place, or the first of all.
func (e *Editor) matchFrom(at int) int {
	for i, match := range e.code.find.matches {
		if match.Start >= at {
			return i
		}
	}
	return 0
}

// goToMatch selects a match in the editor, which scrolls it into view.
func (e *Editor) goToMatch(index int) {
	f := &e.code.find
	f.current, f.start, f.end = index, f.matches[index].Start, f.matches[index].End
	e.reportBuild(e.UI.SetSelection(codeSource, f.start, f.end))
	e.showFind()
}

// showFind marks the matches in the text and says how many there are.
func (e *Editor) showFind() {
	f := &e.code.find
	marks := make([]fluidui.TextHighlight, len(f.matches))
	copy(marks, f.matches)
	if f.current >= 0 {
		marks[f.current].Strong = true
	}
	e.widgets[codeSource].TextHighlights = marks
	count, none := "", len(f.matches) == 0
	switch {
	case f.query == "":
	case none:
		count = "No results"
	case f.current >= 0:
		count = fmt.Sprintf("%d of %d", f.current+1, len(f.matches))
	case len(f.matches) == 1:
		count = "1 result"
	default:
		count = fmt.Sprintf("%d results", len(f.matches))
	}
	e.widgets[codeFindCount].Text = count
	e.widgets[codeFind].Invalid = none && f.query != ""
	for _, id := range []string{codeFindPrevious, codeFindNext, codeReplaceOne, codeReplaceAll} {
		e.widgets[id].Disabled = none
	}
	// The count is beside the field and not in it, so it is spoken when it changes.
	if count != f.spoken {
		f.spoken = count
		if count != "" {
			e.UI.Announce(count)
		}
	}
}

// stepFind goes to the next or the previous match, and round from the last to the first.
func (e *Editor) stepFind(forward bool) {
	e.syncFind(false)
	f := &e.code.find
	n := len(f.matches)
	if n == 0 {
		return
	}
	start, _ := e.findSelection()
	var next int
	switch {
	case f.current >= 0 && forward:
		next = (f.current + 1) % n
	case f.current >= 0:
		next = (f.current + n - 1) % n
	case forward:
		next = e.matchFrom(start)
	default:
		next = n - 1
		for i := n - 1; i >= 0; i-- {
			if f.matches[i].Start < start {
				next = i
				break
			}
		}
	}
	e.goToMatch(next)
}

// replacement is the Replace field's text as the editor holds text: it draws no tab.
func (e *Editor) replacement() string {
	return strings.ReplaceAll(e.code.find.replace, "\t", codeIndent)
}

// replaceText changes the editor's text as typing would, so undo, Save and the
// unsaved mark treat it the same. Completions are for what someone types.
func (e *Editor) replaceText(start, end int, text string) {
	f := &e.code.find
	f.replacing = true
	e.reportBuild(e.UI.ReplaceText(codeSource, start, end, text))
	f.replacing = false
	e.syncFind(false)
}

// replaceMatch replaces the current match and goes to the next. With the caret
// between matches, the first press only goes to one, so what is replaced was seen.
func (e *Editor) replaceMatch() {
	e.syncFind(false)
	f := &e.code.find
	if f.current < 0 {
		e.stepFind(true)
		return
	}
	match := f.matches[f.current]
	e.replaceText(match.Start, match.End, e.replacement())
	// The caret is now after the new text, which may itself hold what is looked for.
	if len(f.matches) > 0 {
		start, _ := e.findSelection()
		e.goToMatch(e.matchFrom(start))
	}
}

// replaceMatches replaces every match in one edit, so one undo brings them all back.
func (e *Editor) replaceMatches() {
	e.syncFind(false)
	f := &e.code.find
	n := len(f.matches)
	if n == 0 {
		return
	}
	runes, with := []rune(f.text), []rune(e.replacement())
	first, last := f.matches[0].Start, f.matches[n-1].End
	var changed []rune
	at := first
	for _, match := range f.matches {
		changed = append(append(changed, runes[at:match.Start]...), with...)
		at = match.End
	}
	e.replaceText(first, last, string(changed))
	if n == 1 {
		e.Status = "Replaced 1 match"
	} else {
		e.Status = fmt.Sprintf("Replaced %d matches", n)
	}
}

// findKey is the bar's keys. Opening it works from anywhere on the Code stage; the
// rest belong to the bar and the editor, so no other field loses Return or Escape.
func (e *Editor) findKey(key fluidui.Key, mods fluidui.Modifiers, focused string) bool {
	if !e.canFind() {
		return false
	}
	f := &e.code.find
	// Command and Control together are another command: full screen on macOS.
	primary := mods.Meta != mods.Control && !mods.Alt
	switch {
	case primary && key == fluidui.KeyF && !mods.Shift:
		e.openFind()
	case primary && key == fluidui.KeyG && !f.open:
		e.openFind()
	case primary && key == fluidui.KeyG:
		e.stepFind(!mods.Shift)
	case !f.open || mods.Meta || mods.Control || mods.Alt:
		return false
	case key == fluidui.KeyEnter && focused == codeFind:
		e.stepFind(!mods.Shift)
	case key == fluidui.KeyEnter && focused == codeReplace && !mods.Shift:
		e.replaceMatch()
	case key == fluidui.KeyEscape && (focused == codeSource || e.inFindBar(focused)):
		e.closeFind(true)
	default:
		return false
	}
	return true
}

func (e *Editor) inFindBar(id string) bool {
	for _, w := range findWidgets {
		if w == id {
			return true
		}
	}
	return false
}

// findMatches is every place the query is in the text, one after another and not
// overlapping, in the rune offsets a text field's selection uses.
func findMatches(text, query string, matchCase bool) []fluidui.TextHighlight {
	in, want := []rune(text), []rune(query)
	if len(want) == 0 || len(want) > len(in) {
		return nil
	}
	if !matchCase {
		// Folded a rune at a time, so the offsets stay those of the text.
		for i, r := range in {
			in[i] = unicode.ToLower(unicode.ToUpper(r))
		}
		for i, r := range want {
			want[i] = unicode.ToLower(unicode.ToUpper(r))
		}
	}
	var matches []fluidui.TextHighlight
	for at := 0; at+len(want) <= len(in); {
		same := true
		for i, r := range want {
			if in[at+i] != r {
				same = false
				break
			}
		}
		if !same {
			at++
			continue
		}
		matches = append(matches, fluidui.TextHighlight{Start: at, End: at + len(want)})
		at += len(want)
	}
	return matches
}
