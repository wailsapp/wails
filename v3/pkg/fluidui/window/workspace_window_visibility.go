package window

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"sort"
	"strings"
)

// Hide keeps a detached window and its component instances alive. It can be
// restored through any workspace's Tab list, or by calling Focus with its view.
// The primary window must remain available for recovery.
func (m *WorkspaceWindows) Hide(view *View) error {
	entry := m.windows[view]
	if !m.registered(entry) || entry == m.main {
		return fmt.Errorf("detached workspace is unavailable")
	}
	if entry.hiddenAt != 0 {
		return nil
	}
	m.serial++
	entry.hiddenAt = m.serial
	for token, transfer := range m.drags {
		if transfer.source == entry {
			transfer.drag.Cancel()
			delete(m.drags, token)
		}
	}
	m.clearPreviews()
	entry.view.UI.CancelPointer()
	entry.view.UI.CloseSelect()
	entry.window.Native.Hide()
	return nil
}

func (m *WorkspaceWindows) hiddenWindows() []fluidui.DockHiddenWindow {
	var entries []*workspaceWindow
	for _, entry := range m.windows {
		if m.registered(entry) && entry.hiddenAt != 0 {
			entries = append(entries, entry)
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].hiddenAt > entries[j].hiddenAt })
	titles := make([]string, len(entries))
	counts := make(map[string]int)
	for i, entry := range entries {
		var labels []string
		for _, id := range workspaceWindowPanels(entry.workspace.Layout()) {
			label := id
			if tab, ok := entry.view.UI.Lookup(entry.workspace.PanelTabID(id)); ok && tab.Text != "" {
				label = tab.Text
			}
			labels = append(labels, label)
		}
		if len(labels) == 0 {
			labels = []string{"Workspace"}
		}
		titles[i] = strings.Join(labels[:min(3, len(labels))], ", ")
		if len(labels) > 3 {
			titles[i] += fmt.Sprintf(" +%d", len(labels)-3)
		}
		counts[titles[i]]++
	}
	result := make([]fluidui.DockHiddenWindow, 0, len(entries))
	for i, entry := range entries {
		title := titles[i]
		if counts[title] > 1 {
			title += fmt.Sprintf(" · Window %d", entry.window.Native.ID())
		}
		result = append(result, fluidui.DockHiddenWindow{Title: title, Show: func() error { return m.Focus(entry.view) }})
	}
	return result
}
