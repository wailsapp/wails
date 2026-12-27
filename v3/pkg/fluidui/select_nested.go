package fluidui

import "strings"

// Nested Select options. A Select's option can hold Children, as a
// dropdown menu's action can: the option opens a submenu of them and chooses
// nothing itself, and choosing one of its children sets the Select's value
// to that child's own Value (values are unique across the whole tree). The
// closed Select shows the chosen option's path, its ancestors' labels and its
// own joined by " ▸ " ("invoice ▸ customer ▸ name"). Right opens a submenu,
// Left closes it, Enter on a submenu row opens it, and typeahead and a
// FilterMenu filter work on the level the keyboard is on. Screen readers
// hear a nested Select's list as a menu of menu items, submenus nested
// under the rows that open them; a flat Select's stays a list box of options.

// selectPathSeparator joins a nested choice's labels in the closed Select.
const selectPathSeparator = " ▸ "

// selectOptionPath is the options from the top level down to the option
// whose value is value, or nil when no option has it.
func selectOptionPath(options []SelectOption, value string) []SelectOption {
	for _, option := range options {
		if option.Kind == MenuSeparator || option.Kind == MenuLabel {
			continue
		}
		if option.Value == value {
			return []SelectOption{option}
		}
		if path := selectOptionPath(option.Children, value); path != nil {
			return append([]SelectOption{option}, path...)
		}
	}
	return nil
}

// selectPathLabel is how the closed Select names the option whose value is
// value: its label, after its ancestors' labels when it is nested. ok is
// false when no option has the value.
func selectPathLabel(options []SelectOption, value string) (string, bool) {
	path := selectOptionPath(options, value)
	if path == nil {
		return "", false
	}
	labels := make([]string, len(path))
	for i, option := range path {
		labels[i] = option.Label
	}
	return strings.Join(labels, selectPathSeparator), true
}

// selectNested reports whether a Select's options hold a submenu.
func selectNested(w *Widget) bool {
	if w == nil || w.Kind != SelectKind {
		return false
	}
	for _, option := range w.Options {
		if len(option.Children) > 0 {
			return true
		}
	}
	return false
}

// selectChoiceIndex is the top-level row the Select's choice is at or under,
// or -1.
func selectChoiceIndex(w *Widget) int {
	path := selectOptionPath(w.Options, w.Choice)
	if path == nil {
		return -1
	}
	for i, option := range w.Options {
		if option.Value == path[0].Value {
			return i
		}
	}
	return -1
}

// closedTypeaheadOptions are the rows a closed Select's typeahead can set it
// to: its top-level options, with the submenu rows passed over, as they
// choose nothing. The rows keep their indexes.
func closedTypeaheadOptions(options []SelectOption) []SelectOption {
	nested := false
	for _, option := range options {
		if len(option.Children) > 0 {
			nested = true
			break
		}
	}
	if !nested {
		return options
	}
	out := make([]SelectOption, len(options))
	for i, option := range options {
		out[i] = option
		if len(option.Children) > 0 {
			out[i].Disabled = true
		}
	}
	return out
}

// selectSubmenuItem draws a nested Select's submenu row: its label, with the
// arrow that says it opens a submenu where a choice's tick goes.
func (r *Renderer) selectSubmenuItem(b Rect, option SelectOption, s State, style iconLabelStyle) {
	draw := func() {
		if s.Focused {
			r.Fill(b, r.Theme.Corner(RadiusSM), r.Theme.Accent)
		}
		fg := r.Theme.PopoverForeground
		if s.Focused {
			fg = r.Theme.AccentForeground
		}
		r.iconLabel(Rect{b.X + 8, b.Y, max(0, b.W-40), b.H}, option.Label, option.Icons, style, fg)
		r.icon(Rect{b.X + b.W - 24, b.Y + (b.H-16)/2, 16, 16}, "chevron-right", r.Theme.MutedForeground)
	}
	if s.Focused {
		r.opacityForDisabled(s.Disabled, draw)
	} else if s.Disabled {
		r.opacity(.5, draw)
	} else {
		r.composited(1, draw)
	}
}
