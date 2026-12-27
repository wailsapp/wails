package fluidui

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// A filtering menu. A Select or Dropdown with FilterMenu set filters
// its open menu as the person types, instead of jumping to the first row that
// starts with the text (typeahead.go): each level of the menu keeps its own
// filter, the rows whose label contains it stay (any case), and a submenu
// stays when any entry under it matches. The first row that can be chosen
// takes the keyboard. Backspace edits the filter; Escape clears it before it
// closes the menu. A submenu opened from a filtered row that matched only by
// its entries opens filtered the same way, so "agent" typed at the top shows
// the components holding an agent and, one Right later, those entries.
//
// The filtered rows are what every part of the menu reads (selectMenu.options):
// drawing, hit testing, the keyboard, scrolling and the accessibility tree, so
// a filtered row is chosen, announced and drawn by the same index. Section
// labels and separators drop out while filtering; a label row at the top says
// what the menu is filtered by, or that nothing matches.

// MenuFilterMatches reports whether a menu entry stays in a menu filtered by
// filter: its label contains it, ignoring case, or (for a submenu) an entry
// under it does. Separators and section labels never match. Tests and
// automation use it to count the keys a person would type.
func MenuFilterMatches(option SelectOption, filter string) bool {
	return menuOptionMatches(option, strings.ToLower(filter))
}

func menuOptionMatches(option SelectOption, lowered string) bool {
	if option.Kind == MenuSeparator || option.Kind == MenuLabel {
		return false
	}
	if strings.Contains(strings.ToLower(option.Label), lowered) {
		return true
	}
	for _, child := range option.Children {
		if menuOptionMatches(child, lowered) {
			return true
		}
	}
	return false
}

// MenuFilterStart is the row of a filtered level (options as it shows them)
// the keyboard starts on: the first whose label starts with filter, else the
// first with a word starting with it, else the first that matches at all, so
// "ro" lands on Row buttons though Properties, above it, contains ro too.
// -1 when nothing can be chosen.
func MenuFilterStart(options []SelectOption, filter string) int {
	lowered := strings.ToLower(filter)
	best, rank := -1, 3
	for i, option := range options {
		if !optionSelectable(option) {
			continue
		}
		label := strings.ToLower(option.Label)
		r := 2
		switch {
		case strings.HasPrefix(label, lowered):
			r = 0
		case menuWordStarts(label, lowered):
			r = 1
		}
		if r < rank {
			best, rank = i, r
		}
		if rank == 0 {
			break
		}
	}
	return best
}

// menuWordStarts reports whether a word of label after the first starts
// with lowered.
func menuWordStarts(label, lowered string) bool {
	for i := 1; i < len(label); i++ {
		if strings.ContainsRune(" (/-·▸'", rune(label[i-1])) && strings.HasPrefix(label[i:], lowered) {
			return true
		}
	}
	return false
}

// menuFilterHeader is the label row at the top of a filtered level.
func menuFilterHeader(filter string, matches int) SelectOption {
	if matches == 0 {
		return SelectOption{Kind: MenuLabel, Label: fmt.Sprintf("No matches for “%s”", filter)}
	}
	return SelectOption{Kind: MenuLabel, Label: "Filter: " + filter}
}

// filterMenuOptions is options as a level filtered by filter shows them.
func filterMenuOptions(options []SelectOption, filter string) []SelectOption {
	lowered := strings.ToLower(filter)
	out := make([]SelectOption, 1, len(options)+1)
	for _, option := range options {
		if menuOptionMatches(option, lowered) {
			out = append(out, option)
		}
	}
	out[0] = menuFilterHeader(filter, len(out)-1)
	return out
}

// filtered is options as the panel at depth shows them.
func (m *selectMenu) filtered(w *Widget, options []SelectOption, depth int) []SelectOption {
	if w == nil || !w.FilterMenu || depth > len(m.levels) {
		return options
	}
	if filter := m.panel(depth).filter; filter != "" {
		return filterMenuOptions(options, filter)
	}
	return options
}

// menuFilters reports whether w's open menu filters as the person types.
func (ui *UI) menuFilters(w *Widget) bool {
	return w != nil && w.FilterMenu && ui.selectMenu != nil && ui.selectMenu.owner == w.ID && !ui.selectMenu.context
}

// setMenuFilter changes the filter of the keyboard's level and puts the
// keyboard on its first row that can be chosen, closing the submenus below it.
func (ui *UI) setMenuFilter(filter string) {
	menu := ui.selectMenu
	w := ui.byID[menu.owner]
	depth := menu.focusDepth
	ui.trimAnimatedMenu(depth)
	panel := menu.panel(depth)
	panel.filter = filter
	panel.scroll = 0
	panel.active = -1
	if filter == "" {
		for i, option := range menu.options(w, depth) {
			if optionSelectable(option) {
				panel.active = i
				break
			}
		}
	} else {
		panel.active = MenuFilterStart(menu.options(w, depth), filter)
	}
	menu.hoverPending = false
	ui.revealSelectOption()
}

// menuFilterText adds typed text to the keyboard level's filter. A Space with
// no filter yet is left to activation, as typeahead leaves it.
func (ui *UI) menuFilterText(text string) {
	panel := ui.selectMenu.panel(ui.selectMenu.focusDepth)
	if text == "" || text == " " && panel.filter == "" {
		return
	}
	ui.setMenuFilter(panel.filter + text)
}

// menuFilterKey handles the keys that edit a filter: Backspace takes off its
// last character and Escape clears it. It reports whether it used the key, so
// Escape closes the menu only once the filter is empty.
func (ui *UI) menuFilterKey(key Key) bool {
	menu := ui.selectMenu
	panel := menu.panel(menu.focusDepth)
	if panel.filter == "" {
		return false
	}
	switch key {
	case KeyBackspace:
		_, size := utf8.DecodeLastRuneInString(panel.filter)
		ui.setMenuFilter(panel.filter[:len(panel.filter)-size])
		return true
	case KeyEscape:
		ui.setMenuFilter("")
		return true
	case KeySpace:
		return true // the text event adds the space to the filter
	}
	return false
}

// inheritMenuFilter filters a submenu the keyboard or pointer just opened from
// a filtered row by the same text, when the row stayed only because entries
// under it match.
func (ui *UI) inheritMenuFilter(w *Widget, depth int, trigger SelectOption) {
	if !ui.menuFilters(w) {
		return
	}
	filter := ui.selectMenu.panel(depth).filter
	if filter == "" || strings.Contains(strings.ToLower(trigger.Label), strings.ToLower(filter)) {
		return
	}
	ui.selectMenu.panel(depth + 1).filter = filter
}

// openFilteredSelect opens a closed filtering Select that has the keyboard on
// the person's first typed character, and starts the filter with it: a
// searchable select opens to search rather than changing its value letter by
// letter.
func (ui *UI) openFilteredSelect(w *Widget, text string) {
	if text == "" || text == " " {
		return
	}
	ui.openSelect(w)
	if ui.menuFilters(w) {
		ui.menuFilterText(text)
	}
}

// OpenMenuRow describes the row the keyboard is on in the open menu: its
// level, its index among the rows that level shows (filtered or not), its
// label and value, and the level's filter. ok is false with no menu open;
// Index is -1 when no row has the keyboard. For tests and automation.
type OpenMenuRow struct {
	Depth, Index         int
	Label, Value, Filter string
}

// OpenMenuRow reports the open menu's keyboard row (OpenMenuRow).
func (ui *UI) OpenMenuRow() (OpenMenuRow, bool) {
	menu := ui.selectMenu
	if menu == nil {
		return OpenMenuRow{}, false
	}
	w := ui.byID[menu.owner]
	if w == nil {
		return OpenMenuRow{}, false
	}
	panel := menu.panel(menu.focusDepth)
	row := OpenMenuRow{Depth: menu.focusDepth, Index: -1, Filter: panel.filter}
	options := menu.options(w, menu.focusDepth)
	if panel.active >= 0 && panel.active < len(options) {
		row.Index, row.Label, row.Value = panel.active, options[panel.active].Label, options[panel.active].Value
	}
	return row, true
}
