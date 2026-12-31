package fluidui

import (
	"strings"
	"time"
	"unicode"
)

type typeaheadSearch struct {
	search string
	typed  time.Time
}

func (s *typeaheadSearch) active(now time.Time) bool {
	return s != nil && s.search != "" && now.Sub(s.typed) < time.Second
}

func (s *typeaheadSearch) match(options []SelectOption, current int, text string, now time.Time) int {
	if !s.active(now) {
		s.search = ""
	}
	// Opening with Space also produces a native text event. Only an existing
	// search can consume spaces; a fresh Space belongs to activation.
	if text == "" || text == " " && s.search == "" {
		return -1
	}
	s.search += text
	s.typed = now
	search := s.search
	runes := []rune(search)
	if len(runes) > 1 && strings.Trim(search, string(runes[0])) == "" {
		search = string(runes[0])
	}
	single := len([]rune(search)) == 1
	search = strings.ToLower(search)
	if current < 0 || current >= len(options) || !optionSelectable(options[current]) {
		current = -1
	}
	for step := 0; step < len(options); step++ {
		index := (max(0, current) + step) % len(options)
		option := options[index]
		if !optionSelectable(option) || single && index == current {
			continue
		}
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(option.Label)), search) {
			if index == current {
				return -1
			}
			return index
		}
	}
	return -1
}

func (ui *UI) closedSelectTypeahead(w *Widget, text string) {
	if w.FilterMenu {
		ui.openFilteredSelect(w, text) // a searchable select opens to search
		return
	}
	if w.selectSearch == nil {
		w.selectSearch = &typeaheadSearch{}
	}
	search := w.selectSearch
	now := ui.typeaheadTime()
	for _, char := range text {
		// A change callback can remove the trigger, redirect focus, disable it,
		// or open a popup. Do not continue the older text batch in that state.
		if ui.byID[w.ID] != w || ui.focused != w.ID || ui.selectMenu != nil || w.selectSearch != search || !ui.available(w) {
			return
		}
		if unicode.IsControl(char) {
			continue
		}
		current := -1
		for i, option := range w.Options {
			if option.Value == w.Choice {
				current = i
				break
			}
		}
		// A submenu row chooses nothing (select_nested.go).
		if index := search.match(closedTypeaheadOptions(w.Options), current, string(char), now); index >= 0 {
			w.Choice = w.Options[index].Value
			ui.emit(w, Change, w.Choice)
		}
	}
}
