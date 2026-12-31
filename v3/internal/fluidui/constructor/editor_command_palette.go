package constructor

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The command palette is every command the editor has, behind one search: Cmd+K (Ctrl+K
// elsewhere), or Cmd+Shift+P as in code editors, from anywhere in a project, a field
// included. Choosing one runs it as the menu or the toolbar would. The Library's own
// widgets are called palette:..., so these are editor:command....
const (
	commandPaletteID     = "command-palette"
	commandPaletteDialog = "editor:command-dialog"
	commandPaletteBody   = "editor:command-body"
	commandPaletteList   = "editor:command"
)

// CommandPaletteOpen reports that the palette is showing.
func (e *Editor) CommandPaletteOpen() bool {
	w := e.widgets[commandPaletteDialog]
	return w != nil && w.Open
}

// OpenCommandPalette shows the palette with every command as it is now, an empty search
// and the first command that can run chosen. Closing it gives focus back to what had it.
func (e *Editor) OpenCommandPalette() error {
	if e.start != nil {
		return fmt.Errorf("the command palette is for a project: open one first")
	}
	if e.CommandPaletteOpen() {
		return nil
	}
	if err := e.mountCommandPalette(); err != nil {
		return err
	}
	if err := e.syncCommandPalette(); err != nil {
		return err
	}
	if err := e.UI.OpenOverlay(commandPaletteDialog); err != nil {
		return err
	}
	e.UI.FocusWidget(commandPaletteList + "::input")
	return nil
}

// CloseCommandPalette puts the palette away without running anything.
func (e *Editor) CloseCommandPalette() {
	if e.CommandPaletteOpen() {
		e.report(e.UI.CloseOverlay(commandPaletteDialog))
	}
}

func (e *Editor) toggleCommandPalette() {
	if e.CommandPaletteOpen() {
		e.CloseCommandPalette()
		return
	}
	e.report(e.OpenCommandPalette())
}

// commandPaletteKey is the palette's shortcut. No field uses either, so it works while
// one has focus.
func (e *Editor) commandPaletteKey(key fluidui.Key, mods fluidui.Modifiers) bool {
	if !(mods.Meta || mods.Control) || mods.Alt || e.start != nil {
		return false
	}
	if key == fluidui.KeyK && !mods.Shift || key == fluidui.KeyP && mods.Shift {
		e.toggleCommandPalette()
		return true
	}
	return false
}

// mountCommandPalette adds the palette the first time it is wanted, so a project that
// never asks for it carries nothing more.
func (e *Editor) mountCommandPalette() error {
	if e.widgets[commandPaletteDialog] != nil {
		return nil
	}
	if err := e.add(&fluidui.Widget{ID: commandPaletteDialog, Kind: fluidui.DialogKind, Text: "Command palette", Dialog: &fluidui.DialogOptions{ContentID: commandPaletteBody}, Flex: &fluidui.FlexStyle{Width: fluidui.Px(600), MaxWidth: fluidui.Px(600)}}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: commandPaletteBody, Parent: commandPaletteDialog, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: 550, H: 340}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column}}); err != nil {
		return err
	}
	return e.add(&fluidui.Widget{ID: commandPaletteList, Parent: commandPaletteBody, Kind: fluidui.CommandKind, Bounds: fluidui.Rect{W: 550, H: 340}, Command: &fluidui.CommandOptions{Placeholder: "Search commands, components, windows and controls…", EmptyText: "No command matches."}, OnEvent: func(ev fluidui.Event) {
		if ev.Type != fluidui.Commit {
			return
		}
		chosen, ok := ev.Value.(fluidui.CommandSelection)
		if !ok {
			return
		}
		e.CloseCommandPalette()
		// A command that says what it did keeps its say; one that fails, or says
		// nothing, is reported as anything else is.
		before := e.Status
		if err := e.RunCommand(chosen.ID); err != nil || e.Status == before {
			e.report(err)
		}
		e.refresh()
	}})
}

// paletteGroups are the palette's headings.
var paletteGroups = map[string]string{CommandGroupActions: "Actions", CommandGroupInsert: "Insert", CommandGroupWindows: "Windows and views", CommandGroupLayers: "Controls"}

// syncCommandPalette gives the palette the commands as they are now, and clears its
// search.
func (e *Editor) syncCommandPalette() error {
	w := e.widgets[commandPaletteList]
	if w == nil {
		return fmt.Errorf("the command palette is not there")
	}
	commands := e.Commands()
	items := make([]fluidui.CommandItem, 0, len(commands))
	present := map[string]bool{}
	first := ""
	for _, command := range commands {
		if command.Hidden {
			continue
		}
		hint := command.Shortcut
		if command.Disabled && command.DisabledReason != "" {
			hint = paletteReason(command.DisabledReason) // in place of keys that would do nothing
		}
		items = append(items, fluidui.CommandItem{ID: command.ID, Text: command.Title, Group: command.Group, Shortcut: hint, Keywords: command.Keywords, Disabled: command.Disabled})
		present[command.Group] = true
		if first == "" && !command.Disabled {
			first = command.ID
		}
	}
	var groups []fluidui.CommandGroup
	for _, id := range commandGroups {
		if present[id] {
			heading := paletteGroups[id]
			if window := e.Document.CurrentWindow(); id == CommandGroupLayers && window != nil && window.Title != "" {
				heading += " · " + window.Title
			}
			groups = append(groups, fluidui.CommandGroup{ID: id, Heading: heading, SeparatorBefore: len(groups) > 0})
		}
	}
	w.Command.Items, w.Command.Groups, w.Command.Selected = items, groups, ""
	if err := e.UI.SetCommandQuery(commandPaletteList, ""); err != nil {
		return err
	}
	if first != "" {
		return e.UI.SetCommandSelected(commandPaletteList, first)
	}
	return nil
}

// paletteReason is what the palette shows beside a disabled command: the first clause of
// why, with a capital, short enough for the line.
func paletteReason(reason string) string {
	for _, cut := range []string{":", ";", " ("} {
		if first, _, ok := strings.Cut(reason, cut); ok {
			reason = first
		}
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return ""
	}
	return strings.ToUpper(reason[:1]) + reason[1:]
}
