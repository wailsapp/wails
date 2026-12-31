package fluidui

import "strings"

// A menu item's Shortcut is what it shows at its end, "Ctrl+N" or "⌘⇧S". While the
// menu is open, pressing that shortcut chooses the item, as a desktop menu does.

// shortcutMatches reports whether a displayed shortcut such as "Ctrl+N", "⌘⇧S" or
// "Alt+F4" names key pressed with modifiers. Ctrl, Cmd and Meta are
// interchangeable, as they are for the editing shortcuts.
func shortcutMatches(shortcut string, key Key, modifiers Modifiers) bool {
	var want Modifiers
	var name string
	for _, part := range strings.FieldsFunc(shortcut, func(r rune) bool { return r == '+' || r == ' ' }) {
		rest := []rune(part)
		for len(rest) > 0 {
			switch rest[0] {
			case '⌘', '⌃':
				want.Control = true
			case '⇧':
				want.Shift = true
			case '⌥':
				want.Alt = true
			default:
				goto word
			}
			rest = rest[1:]
		}
		continue
	word:
		switch word := strings.ToLower(string(rest)); word {
		case "ctrl", "control", "cmd", "command", "meta":
			want.Control = true
		case "shift":
			want.Shift = true
		case "alt", "option", "opt":
			want.Alt = true
		default:
			name = word
		}
	}
	if name == "" {
		return false
	}
	alias := map[string]Key{"esc": KeyEscape, "return": KeyEnter, "del": KeyDelete, "pgup": KeyPageUp, "pgdn": KeyPageDown, "-": KeyMinus, "=": KeyEqual}
	if k, ok := alias[name]; ok {
		name = string(k)
	}
	have := Modifiers{Shift: modifiers.Shift, Control: modifiers.Control || modifiers.Meta, Alt: modifiers.Alt}
	return Key(name) == key && have == want
}

// menuShortcut chooses the open menu's item whose Shortcut matches the key press,
// and reports whether there was one. A key with no modifier is left to the menu's
// navigation, except a function key, and a character with Shift alone to its
// typeahead; Shift with a key that types nothing, Shift+Delete, can be a shortcut.
func (ui *UI) menuShortcut(key Key, modifiers Modifiers) bool {
	if !modifiers.Control && !modifiers.Meta && !modifiers.Alt && !functionKey(key) &&
		(!modifiers.Shift || len([]rune(string(key))) == 1 || key == KeySpace) {
		return false
	}
	menu := ui.selectMenu
	w := ui.byID[menu.owner]
	for depth := 0; depth <= len(menu.levels); depth++ {
		for i, option := range menu.options(w, depth) {
			if option.Shortcut != "" && optionSelectable(option) && shortcutMatches(option.Shortcut, key, modifiers) {
				menu.focusDepth = depth
				ui.chooseSelect(i)
				return true
			}
		}
	}
	return false
}

// functionKey reports whether key is F1 to F24.
func functionKey(key Key) bool {
	name := string(key)
	return len(name) >= 2 && len(name) <= 3 && name[0] == 'f' && strings.Trim(name[1:], "0123456789") == ""
}
