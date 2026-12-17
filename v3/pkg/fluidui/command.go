package fluidui

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"
	"unicode/utf16"
)

// CommandItem is an action in a command menu. ID must be unique in its menu.
// Value defaults to Text; Keywords are additional search aliases. Group names
// a CommandGroup ID, or is empty for an ungrouped action. Shortcut is a visual
// hint, not an automatically registered global keyboard shortcut.
type CommandItem struct {
	ID, Text, Value, Group, Icon, Shortcut string
	Icons                                  IconSlots
	Keywords                               []string
	Disabled                               bool
	// PaintIcon draws custom content in the 16px icon slot. When present it
	// takes precedence over Icons.Leading and Icon and inherits clipping and opacity.
	PaintIcon func(*Renderer, Rect)
}

// CommandGroup supplies a heading and optional separator before a group.
// Groups retain declaration order without a query and are ranked by their best
// matching item while filtering. Separators are hidden during filtering.
type CommandGroup struct {
	ID, Heading     string
	SeparatorBefore bool
}

// CommandOptions configures a searchable action list. Its generated InputKind
// child, ID+"::input", owns keyboard focus and supports the normal text editing
// and clipboard APIs. Selected is an item ID. Query and Selected can be changed
// with SetCommandQuery and SetCommandSelected. Filter returns a positive score
// for a match (higher scores sort first); nil uses cmdk's default fuzzy scorer.
// DisableFiltering displays every item in declaration order.
type CommandOptions struct {
	textScale                                   float64
	Items                                       []CommandItem
	Groups                                      []CommandGroup
	Query, Selected, Placeholder, EmptyText     string
	Loop, DisableFiltering                      bool
	DisablePointerSelection, DisableVimBindings bool
	Filter                                      func(value, search string, keywords []string) float64
	rows                                        []commandRow
	visible                                     []int
	scrollY, contentHeight                      float64
	pressed                                     string
	lastQuery                                   string
	searchLabel                                 string
}

// CommandState is emitted with Change when the query or active result changes.
// VisibleIDs is a copy in display order; disabled results remain visible.
type CommandState struct {
	Query, Selected string
	VisibleIDs      []string
}

// CommandSelection is emitted with Commit on Enter or a completed item click.
// Merely moving the active result or editing the query does not invoke actions.
type CommandSelection struct {
	ID, Value, Text, Query string
}

type commandRow struct {
	item, group int
	y, height   float64
}

const commandInputHeight = 36.

func (ui *UI) validateCommand(w *Widget) error {
	if ui.byID[w.ID+"::input"] != nil {
		return fmt.Errorf("command input ID already exists")
	}
	if w.Command == nil {
		return nil
	}
	groups, items := map[string]bool{"": true}, make(map[string]bool)
	for _, group := range w.Command.Groups {
		if groups[group.ID] {
			return fmt.Errorf("command group ID %q is empty or repeated", group.ID)
		}
		groups[group.ID] = true
	}
	for _, item := range w.Command.Items {
		if item.ID == "" || items[item.ID] {
			return fmt.Errorf("command item ID %q is empty or repeated", item.ID)
		}
		if !groups[item.Group] {
			return fmt.Errorf("unknown command group %q", item.Group)
		}
		items[item.ID] = true
	}
	if w.Command.Selected != "" && !items[w.Command.Selected] {
		return fmt.Errorf("unknown selected command item %q", w.Command.Selected)
	}
	return nil
}

func (ui *UI) initCommand(w *Widget) error {
	if w.Command == nil {
		w.Command = &CommandOptions{}
	}
	c := w.Command
	if c.Placeholder == "" {
		c.Placeholder = "Type a command or search..."
	}
	if c.EmptyText == "" {
		c.EmptyText = "No results found."
	}
	c.Query = normalizeInputText(&Widget{Kind: InputKind}, c.Query)
	c.searchLabel = ui.Locale().Text("command-search-label")
	input := &Widget{ID: w.ID + "::input", Kind: InputKind, Parent: w.ID, Text: c.Query, Placeholder: c.Placeholder,
		Accessibility: &AccessibilityOptions{Label: &c.searchLabel}}
	input.OnEvent = func(e Event) {
		if e.Type == Change {
			c.Query = input.Text
			ui.refreshCommand(w, true)
			ui.emit(w, Change, ui.commandState(w))
		}
	}
	if err := ui.Add(input); err != nil {
		return err
	}
	ui.layoutCommand(w)
	return nil
}

func commandValue(item CommandItem) string {
	if item.Value != "" {
		return strings.TrimSpace(item.Value)
	}
	return strings.TrimSpace(item.Text)
}

func (ui *UI) commandState(w *Widget) CommandState {
	c := w.Command
	state := CommandState{Query: c.Query, Selected: c.Selected, VisibleIDs: make([]string, 0, len(c.visible))}
	for _, index := range c.visible {
		state.VisibleIDs = append(state.VisibleIDs, c.Items[index].ID)
	}
	return state
}

// CommandState returns the current query and ordered results.
func (ui *UI) CommandState(id string) (CommandState, error) {
	w := ui.byID[id]
	if w == nil || w.Kind != CommandKind {
		return CommandState{}, fmt.Errorf("unknown command %q", id)
	}
	ui.refreshCommand(w, false)
	return ui.commandState(w), nil
}

// SetCommandQuery updates the input and recomputes results without invoking an
// action. It also resets the input's editing history, like assigning new text.
func (ui *UI) SetCommandQuery(id, query string) error {
	w := ui.byID[id]
	if w == nil || w.Kind != CommandKind {
		return fmt.Errorf("unknown command %q", id)
	}
	query = normalizeInputText(&Widget{Kind: InputKind}, query)
	if query == w.Command.Query {
		return nil
	}
	w.Command.Query = query
	input := ui.byID[id+"::input"]
	input.Text, input.cursor = query, len([]rune(query))
	input.selectionAnchor, input.editHistory = input.cursor, nil
	ui.textEditReveal(input)
	ui.refreshCommand(w, true)
	ui.emit(w, Change, ui.commandState(w))
	return nil
}

// SetCommandSelected changes the active result to an enabled, visible item.
func (ui *UI) SetCommandSelected(id, itemID string) error {
	w := ui.byID[id]
	if w == nil || w.Kind != CommandKind {
		return fmt.Errorf("unknown command %q", id)
	}
	ui.refreshCommand(w, false)
	for _, index := range w.Command.visible {
		item := w.Command.Items[index]
		if item.ID == itemID && !item.Disabled {
			ui.selectCommandItem(w, itemID, true)
			return nil
		}
	}
	return fmt.Errorf("command result %q is not enabled and visible", itemID)
}

// SetCommandItems replaces the actions, keeping the query and focus. Items follow
// the rules of CommandOptions.Items; a removed Selected item is cleared.
func (ui *UI) SetCommandItems(id string, items []CommandItem) error {
	w := ui.byID[id]
	if w == nil || w.Kind != CommandKind {
		return fmt.Errorf("unknown command %q", id)
	}
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		if item.ID == "" || seen[item.ID] {
			return fmt.Errorf("command item ID %q is empty or repeated", item.ID)
		}
		seen[item.ID] = true
	}
	c := w.Command
	c.Items = append([]CommandItem(nil), items...)
	if !seen[c.Selected] {
		c.Selected = ""
	}
	ui.refreshCommand(w, true)
	return nil
}

func (ui *UI) layoutCommands() {
	for _, w := range ui.widgets {
		if w.Kind == CommandKind {
			ui.layoutCommand(w)
		}
	}
}

func (ui *UI) layoutCommand(w *Widget) {
	if input := ui.byID[w.ID+"::input"]; input != nil {
		// The shared text editor has 13px horizontal text padding. The command
		// wrapper positions the actual text at x=36 and its right edge at w-12.
		input.Bounds = Rect{23, -2.5, math.Max(0, w.Bounds.W-22), 40 * ui.TextScale()}
		input.Placeholder = w.Command.Placeholder
	}
	ui.refreshCommand(w, false)
}

func (ui *UI) refreshCommand(w *Widget, reset bool) {
	c := w.Command
	c.textScale = ui.TextScale()
	queryChanged := c.Query != c.lastQuery
	c.lastQuery = c.Query
	scores := make([]float64, len(c.Items))
	filter := c.Filter
	if filter == nil {
		filter = commandScore
	}
	for index, item := range c.Items {
		scores[index] = 1
		if c.Query != "" && !c.DisableFiltering {
			keywords := make([]string, len(item.Keywords))
			for index, keyword := range item.Keywords {
				keywords[index] = strings.TrimSpace(keyword)
			}
			scores[index] = filter(commandValue(item), c.Query, keywords)
			if !finite(scores[index]) {
				scores[index] = 0
			}
		}
	}
	groupOrder := make([]int, len(c.Groups)+1)
	groupScore := make([]float64, len(groupOrder))
	for index := range groupOrder {
		groupOrder[index] = index - 1
		name := ""
		if index > 0 {
			name = c.Groups[index-1].ID
		}
		for itemIndex, item := range c.Items {
			if item.Group == name {
				groupScore[index] = math.Max(groupScore[index], scores[itemIndex])
			}
		}
	}
	if c.Query != "" && !c.DisableFiltering {
		// Ungrouped items remain above groups, matching cmdk's DOM arrangement.
		sort.SliceStable(groupOrder[1:], func(i, j int) bool { return groupScore[groupOrder[i+1]+1] > groupScore[groupOrder[j+1]+1] })
	}
	c.rows, c.visible, c.contentHeight = c.rows[:0], c.visible[:0], 0
	for _, groupIndex := range groupOrder {
		groupName := ""
		if groupIndex >= 0 {
			groupName = c.Groups[groupIndex].ID
		}
		indices := make([]int, 0)
		for index, item := range c.Items {
			if item.Group == groupName && scores[index] > 0 {
				indices = append(indices, index)
			}
		}
		if len(indices) == 0 {
			continue
		}
		if c.Query != "" && !c.DisableFiltering {
			sort.SliceStable(indices, func(i, j int) bool { return scores[indices[i]] > scores[indices[j]] })
		}
		if groupIndex >= 0 && c.Groups[groupIndex].SeparatorBefore && c.Query == "" {
			c.rows = append(c.rows, commandRow{item: -2, group: groupIndex, y: c.contentHeight, height: 1})
			c.contentHeight++
		}
		if groupIndex >= 0 {
			c.contentHeight += 4
		}
		if groupIndex >= 0 && c.Groups[groupIndex].Heading != "" {
			c.rows = append(c.rows, commandRow{item: -1, group: groupIndex, y: c.contentHeight, height: 28 * c.textScale})
			c.contentHeight += 28 * c.textScale
		}
		for _, index := range indices {
			c.rows = append(c.rows, commandRow{item: index, group: groupIndex, y: c.contentHeight, height: 32 * c.textScale})
			c.visible = append(c.visible, index)
			c.contentHeight += 32 * c.textScale
		}
		if groupIndex >= 0 {
			c.contentHeight += 4
		}
	}
	if len(c.visible) == 0 {
		c.contentHeight = 68 * c.textScale
	}
	found := false
	for _, index := range c.visible {
		if c.Items[index].ID == c.Selected && !c.Items[index].Disabled {
			found = true
		}
	}
	if reset || queryChanged || !found {
		c.Selected = ""
		for _, index := range c.visible {
			if !c.Items[index].Disabled {
				c.Selected = c.Items[index].ID
				break
			}
		}
	}
	c.scrollY = clamp(c.scrollY, 0, math.Max(0, c.contentHeight-commandListHeight(w)))
	if reset || queryChanged {
		ui.revealCommand(w)
	}
}

func commandListHeight(w *Widget) float64 {
	return math.Min(300, math.Max(0, w.Bounds.H-commandInputHeight*commandScale(w)))
}

func (ui *UI) commandListBounds(w *Widget) Rect {
	b := ui.worldBounds(w)
	return Rect{b.X, b.Y + commandInputHeight*commandScale(w), b.W, commandListHeight(w)}
}

func (ui *UI) revealCommand(w *Widget) {
	ui.revealCommandItem(w, w.Command.Selected)
}

func (ui *UI) revealCommandItem(w *Widget, id string) {
	c := w.Command
	for _, row := range c.rows {
		if row.item >= 0 && c.Items[row.item].ID == id {
			c.scrollY += revealDelta(row.y-4, row.height+8, c.scrollY, commandListHeight(w))
			c.scrollY = clamp(c.scrollY, 0, math.Max(0, c.contentHeight-commandListHeight(w)))
			return
		}
	}
}

func (ui *UI) selectCommandItem(w *Widget, id string, reveal bool) {
	changed := w.Command.Selected != id
	w.Command.Selected = id
	if reveal {
		ui.revealCommand(w)
	}
	if changed {
		ui.emit(w, Change, ui.commandState(w))
	}
}

func (ui *UI) commandOwner(w *Widget) *Widget {
	if w != nil && w.Kind == CommandKind {
		return w
	}
	if w != nil && w.Kind == InputKind {
		if p := ui.byID[w.Parent]; p != nil && p.Kind == CommandKind && w.ID == p.ID+"::input" {
			return p
		}
	}
	return nil
}

func (ui *UI) commandItemAt(w *Widget, x, y float64) string {
	lx, ly := ui.inputPoint(w, x, y)
	if !ui.commandListBounds(w).Contains(lx, ly) || !ui.pointVisible(w, x, y) {
		return ""
	}
	localY := ly - ui.worldBounds(w).Y - commandInputHeight*commandScale(w) + w.Command.scrollY
	for _, row := range w.Command.rows {
		if row.item >= 0 && localY >= row.y && localY < row.y+row.height {
			item := w.Command.Items[row.item]
			if !item.Disabled {
				return item.ID
			}
		}
	}
	return ""
}

func (ui *UI) commandPointerDown(x, y float64) bool {
	hit := ui.hit(x, y)
	w := ui.commandOwner(hit)
	if w == nil {
		return false
	}
	_, ly := ui.inputPoint(w, x, y)
	if hit.Kind == InputKind && ly < ui.worldBounds(w).Y+commandInputHeight*commandScale(w) {
		return false
	}
	ui.refreshCommand(w, false)
	ui.setFocus(ui.byID[w.ID+"::input"], false)
	ui.captured, w.Command.pressed = w.ID, ui.commandItemAt(w, x, y)
	if w.Command.pressed != "" {
		ui.selectCommandItem(w, w.Command.pressed, false)
	}
	return true
}

func (ui *UI) commandPointerMove(x, y float64, moved bool) {
	if !moved {
		return
	}
	if captured := ui.byID[ui.captured]; captured != nil && captured.Kind != CommandKind {
		return
	}
	w := ui.commandOwner(ui.hit(x, y))
	if w == nil || w.Command.DisablePointerSelection {
		return
	}
	if id := ui.commandItemAt(w, x, y); id != "" {
		ui.selectCommandItem(w, id, false)
	}
}

func (ui *UI) commandPointerUp(x, y float64) bool {
	w := ui.byID[ui.captured]
	if w == nil || w.Kind != CommandKind {
		return false
	}
	ui.captured = ""
	pressed := w.Command.pressed
	w.Command.pressed = ""
	if pressed != "" && ui.available(w) && ui.commandOwner(ui.hit(x, y)) == w && ui.commandItemAt(w, x, y) == pressed {
		ui.commitCommand(w, pressed)
	}
	return true
}

func (ui *UI) commandWheel(w *Widget, dx, dy float64) bool {
	_, dy = ui.inputVector(w, dx, dy)
	old := w.Command.scrollY
	w.Command.scrollY = clamp(old+dy, 0, math.Max(0, w.Command.contentHeight-commandListHeight(w)))
	if old != w.Command.scrollY {
		ui.emit(w, Scroll, ScrollOffset{Y: w.Command.scrollY})
		return true
	}
	return false
}

func (ui *UI) commandKey(focused *Widget, key Key, mods Modifiers) bool {
	w := ui.commandOwner(focused)
	if w == nil || !ui.available(w) {
		return false
	}
	ui.refreshCommand(w, false)
	c := w.Command
	if mods.Control && !c.DisableVimBindings {
		switch key {
		case Key("j"), Key("n"):
			key = KeyDown
		case Key("k"), Key("p"):
			key = KeyUp
		}
	}
	if key == KeyEnter {
		ui.commitCommand(w, c.Selected)
		return true
	}
	direction := 0
	switch key {
	case KeyUp, KeyPageUp:
		direction = -1
	case KeyDown, KeyPageDown:
		direction = 1
	case KeyHome, KeyEnd:
	default:
		return false
	}
	enabled := make([]string, 0, len(c.visible))
	current := -1
	for _, index := range c.visible {
		item := c.Items[index]
		if !item.Disabled {
			if item.ID == c.Selected {
				current = len(enabled)
			}
			enabled = append(enabled, item.ID)
		}
	}
	if len(enabled) == 0 {
		return true
	}
	next := current + direction
	if key == KeyHome || key == KeyUp && mods.Meta {
		next = 0
	} else if key == KeyEnd || key == KeyDown && mods.Meta {
		next = len(enabled) - 1
	} else if (key == KeyUp || key == KeyDown) && mods.Alt {
		next = ui.commandGroupIndex(w, enabled, current, direction)
	} else if key == KeyPageDown || key == KeyPageUp {
		next = current + direction*max(1, int(commandListHeight(w)/(32*commandScale(w))))
	} else if c.Loop {
		next = (next + len(enabled)) % len(enabled)
	}
	next = max(0, min(len(enabled)-1, next))
	ui.selectCommandItem(w, enabled[next], true)
	return true
}

func (ui *UI) commandGroupIndex(w *Widget, enabled []string, current, direction int) int {
	groups := make(map[string]string, len(w.Command.Items))
	for _, item := range w.Command.Items {
		groups[item.ID] = item.Group
	}
	if current < 0 {
		return 0
	}
	group := groups[enabled[current]]
	if group == "" {
		return current + direction
	}
	for index := current + direction; index >= 0 && index < len(enabled); index += direction {
		if target := groups[enabled[index]]; target != "" && target != group {
			for index > 0 && groups[enabled[index-1]] == target {
				index--
			}
			return index
		}
	}
	return current + direction
}

func (ui *UI) commitCommand(w *Widget, id string) bool {
	if ui.byID[w.ID] != w || w.Command == nil || !ui.available(w) {
		return false
	}
	ui.refreshCommand(w, false)
	for _, index := range w.Command.visible {
		item := w.Command.Items[index]
		if item.ID == id && !item.Disabled {
			return ui.invokeAccessibilityPart(w, commandAccessibilityKey(id), func() bool {
				ui.emit(w, Commit, CommandSelection{ID: id, Value: commandValue(item), Text: item.Text, Query: w.Command.Query})
				return true
			})
		}
	}
	return false
}

func (ui *UI) drawCommand(r *Renderer, w *Widget) {
	b, c := w.Bounds, w.Command
	if !ui.skinPart(r, &PartPaint{Kind: PartCommandSurface, Bounds: b}) {
		r.Fill(b, r.Theme.Corner(RadiusMD), r.Theme.Popover)
		r.Fill(Rect{b.X, b.Y + commandInputHeight*commandScale(w) - 1, b.W, 1}, 0, r.Theme.Border)
		// Lucide Search: circle centre 11,11 radius 8, handle (16.65,16.65)-(21,21).
		search := Rect{b.X + 12, b.Y + 9.5, 16, 16}
		r.Border(Rect{search.X + 4./3, search.Y + 4./3, 12, 12}, 6, 4./3, alpha(r.Theme.PopoverForeground, .5))
		r.svgLine(search.X, search.Y, 16, [][2]float64{{16.65, 16.65}, {21, 21}}, alpha(r.Theme.PopoverForeground, .5))
	}
	view := Rect{b.X, b.Y + commandInputHeight*commandScale(w), b.W, commandListHeight(w)}
	r.clip(view, 0, func() {
		if len(c.visible) == 0 {
			r.Text(Rect{view.X, view.Y + 24, view.W, 20 * commandScale(w)}, c.EmptyText, 14, 400, r.Theme.PopoverForeground, true)
		}
		for _, row := range c.rows {
			box := Rect{view.X + 4, view.Y + row.y - c.scrollY, math.Max(0, view.W-8), row.height}
			if row.group < 0 {
				box.X, box.W = view.X, view.W
			}
			if box.Y+box.H <= view.Y || box.Y >= view.Y+view.H {
				continue
			}
			switch row.item {
			case -2:
				r.Fill(Rect{view.X, box.Y, view.W, 1}, 0, r.Theme.Border)
			case -1:
				r.Text(Rect{box.X + 8, box.Y + 6, box.W - 16, 16}, c.Groups[row.group].Heading, 12, 500, r.Theme.MutedForeground, false)
			default:
				ui.drawCommandItem(r, c, row.item, box)
			}
		}
	})
}

func (ui *UI) drawCommandItem(r *Renderer, c *CommandOptions, index int, b Rect) {
	item := c.Items[index]
	draw := func() {
		fg := r.Theme.Foreground
		selected := item.ID == c.Selected && !item.Disabled
		part := PartPaint{Kind: PartCommandItem, Bounds: b, Label: item.Text, Selected: selected, State: State{Disabled: item.Disabled, Focused: selected}}
		if ui.skinPart(r, &part) {
			if part.Ink.A != 0 {
				fg = part.Ink
			} else if selected {
				fg = r.Theme.AccentForeground
			}
		} else if selected {
			r.Fill(b, r.Theme.Corner(RadiusSM), r.Theme.Accent)
			fg = r.Theme.AccentForeground
		}
		x := b.X + 8
		icons := item.Icons.withFallback(item.Icon)
		if icons.Options.Color == nil {
			icons.Options.Color = r.Theme.MutedForeground
		}
		if icons.hasLeading() || item.PaintIcon != nil {
			iconBounds := Rect{x, b.Y + 8, 16, 16}
			if item.PaintIcon != nil {
				r.clip(iconBounds, 0, func() { item.PaintIcon(r, iconBounds) })
			} else {
				r.slotIcon(iconBounds, icons.Leading, icons.legacy, icons.Options, r.Theme.MutedForeground)
			}
			x += 24
		}
		width := b.X + b.W - 8 - x
		if item.Shortcut != "" {
			shortcutWidth, _ := r.Measure(item.Shortcut, 12, 400)
			shortcutWidth += float64(len([]rune(item.Shortcut))) * 1.2
			r.trackedText(Rect{b.X + b.W - 8 - shortcutWidth, b.Y + 8, shortcutWidth, 16}, item.Shortcut, 12, 400, r.Theme.MutedForeground, 1.2)
			width -= shortcutWidth + 8
		}
		icons.Leading, icons.legacy = 0, ""
		r.clip(Rect{x, b.Y, math.Max(0, width), b.H}, 0, func() {
			r.iconLabel(Rect{x, b.Y + 6, max(0, width), 20}, item.Text, icons, menuLabelStyle, fg)
		})
	}
	if item.Disabled {
		r.clip(b, 0, func() { r.opacity(.5, draw) })
	} else {
		draw()
	}
}

func (ui *UI) drawCommandInput(r *Renderer, w *Widget, s State) bool {
	owner := ui.commandOwner(w)
	if owner == nil || w.Kind != InputKind {
		return false
	}
	s.Focused = ui.focused == w.ID
	draw := func() { ui.drawEditableText(r, w, ui.textPresentationFor(w), s) }
	if opacity := s.DisabledOpacity(.5); opacity < 1 {
		r.clip(w.Bounds, 0, func() { r.WithOpacity(opacity, draw) })
	} else {
		draw()
	}
	return true
}

// commandScore follows cmdk 1.1.1's command-score, including word boundaries,
// gaps, case penalties and adjacent transpositions. UTF-16 offsets preserve the
// browser scorer's treatment of supplementary characters.
//
// Copyright (c) 2022 Paco Coursey. MIT License:
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
func commandScore(value, query string, keywords []string) float64 {
	if len(keywords) > 0 {
		value += " " + strings.Join(keywords, " ")
	}
	original, search := utf16.Encode([]rune(value)), utf16.Encode([]rune(query))
	lowerValue, lowerSearch := commandNormalized(value), commandNormalized(query)
	memo := make(map[[2]int]float64)
	var score func(int, int) float64
	score = func(start, offset int) float64 {
		if offset >= len(search) {
			if start == len(original) {
				return 1
			}
			return .99
		}
		key := [2]int{start, offset}
		if result, ok := memo[key]; ok {
			return result
		}
		best := 0.
		for index := start; index < len(lowerValue); index++ {
			if commandUnit(lowerValue, index) != commandUnit(lowerSearch, offset) {
				continue
			}
			candidate := score(index+1, offset+1)
			if candidate > best {
				if index != start {
					switch {
					case commandPunctuation(commandUnit(original, index-1)):
						candidate *= .8
						if start > 0 {
							candidate *= math.Pow(.999, float64(commandBoundaryCount(original, start, index-1, false)))
						}
					case commandSpace(commandUnit(original, index-1)):
						candidate *= .9
						if start > 0 {
							candidate *= math.Pow(.999, float64(commandBoundaryCount(original, start, index-1, true)))
						}
					default:
						candidate *= .17
						if start > 0 {
							candidate *= math.Pow(.999, float64(index-start))
						}
					}
				}
				if commandUnit(original, index) != commandUnit(search, offset) {
					candidate *= .9999
				}
			}
			previous, next := commandUnit(lowerValue, index-1), commandUnit(lowerSearch, offset+1)
			if candidate < .1 && previous == next || next == commandUnit(lowerSearch, offset) && previous != commandUnit(lowerSearch, offset) {
				candidate = math.Max(candidate, score(index+1, offset+2)*.1)
			}
			best = math.Max(best, candidate)
		}
		memo[key] = best
		return best
	}
	return score(0, 0)
}

func commandUnit(value []uint16, index int) int {
	if index < 0 || index >= len(value) {
		return -1
	}
	return int(value[index])
}

func commandPunctuation(ch int) bool { return strings.ContainsRune(`\/_+.#"@[({&`, rune(ch)) }

func commandSpace(ch int) bool {
	return ch == '-' || ch == 0xfeff || ch != 0x85 && unicode.IsSpace(rune(ch))
}

func commandNormalized(value string) []uint16 {
	// JavaScript lowercases a final Greek sigma contextually; Go's simple rune
	// lowercasing does not. Dotted capital I also expands to two code points.
	runes := []rune(value)
	for index, ch := range runes {
		if ch == 'Σ' && commandCasedNeighbor(runes, index, -1) && !commandCasedNeighbor(runes, index, 1) {
			runes[index] = 'ς'
		}
	}
	value = strings.ToLower(strings.ReplaceAll(string(runes), "İ", "i\u0307"))
	return utf16.Encode([]rune(strings.Map(func(ch rune) rune {
		if commandSpace(int(ch)) {
			return ' '
		}
		return ch
	}, value)))
}

func commandCasedNeighbor(value []rune, index, direction int) bool {
	for next := index + direction; next >= 0 && next < len(value); next += direction {
		ch := value[next]
		if unicode.Is(unicode.Mn, ch) || unicode.Is(unicode.Me, ch) || unicode.Is(unicode.Cf, ch) || unicode.Is(unicode.Lm, ch) || unicode.Is(unicode.Sk, ch) || strings.ContainsRune("'.:\u00b7\u0387\u05f4\u2019\u2024\ufe13\ufe52\ufe55\uff07\uff0e\uff1a", ch) {
			continue
		}
		return unicode.IsUpper(ch) || unicode.IsLower(ch) || unicode.IsTitle(ch) || unicode.Is(unicode.Other_Uppercase, ch) || unicode.Is(unicode.Other_Lowercase, ch)
	}
	return false
}

func commandBoundaryCount(value []uint16, start, end int, space bool) int {
	count := 0
	for index := start; index < end && index < len(value); index++ {
		if space && commandSpace(int(value[index])) || !space && commandPunctuation(int(value[index])) {
			count++
		}
	}
	return count
}

func commandScale(w *Widget) float64 {
	if w.Command == nil || w.Command.textScale == 0 {
		return 1
	}
	return w.Command.textScale
}
