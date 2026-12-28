package window

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type WindowMode = fluidui.DockWindowMode

const (
	WindowWorkspace   = fluidui.DockWindowWorkspace
	WindowCompact     = fluidui.DockWindowCompact
	WindowContentOnly = fluidui.DockWindowContentOnly
)

func (m *WorkspaceWindows) validateMode(mode WindowMode) error {
	if mode > WindowContentOnly {
		return fmt.Errorf("unknown window mode %d", mode)
	}
	if mode == WindowContentOnly && (!m.options.AllowContentOnly || m.options.OnModeChange == nil) {
		return fmt.Errorf("content-only windows require application-supplied window controls")
	}
	return nil
}

// Detach moves one visible panel into a new native window. Creation and transfer
// finish asynchronously; errors go to OnError and leave the source intact.
func (m *WorkspaceWindows) Detach(view *View, panel string, mode WindowMode) error {
	entry := m.windows[view]
	if !m.available(entry) {
		return fmt.Errorf("workspace window is unavailable")
	}
	if err := m.validateMode(mode); err != nil {
		return err
	}
	drag, err := entry.workspace.BeginTabDrag(panel)
	if err != nil {
		return err
	}
	m.detach(&workspaceWindowDrag{source: entry, drag: drag, mode: mode})
	return nil
}

// DetachGroup moves all of a group's tabs into a new native window together.
func (m *WorkspaceWindows) DetachGroup(view *View, group string, mode WindowMode) error {
	entry := m.windows[view]
	if !m.available(entry) {
		return fmt.Errorf("workspace window is unavailable")
	}
	if err := m.validateMode(mode); err != nil {
		return err
	}
	drag, err := entry.workspace.BeginGroupDrag(group)
	if err != nil {
		return err
	}
	m.detach(&workspaceWindowDrag{source: entry, drag: drag, mode: mode})
	return nil
}

// SetMode switches presentation without remounting any content. Compact and
// content-only modes require exactly one visible panel. Adding another panel
// automatically promotes the window to Workspace mode on its next update.
func (m *WorkspaceWindows) SetMode(view *View, mode WindowMode) error {
	entry := m.windows[view]
	if !m.available(entry) || entry == m.main {
		return fmt.Errorf("detached workspace is unavailable")
	}
	if err := m.validateMode(mode); err != nil {
		return err
	}
	if mode != WindowWorkspace && entry.workspace.SinglePanel() == "" {
		return fmt.Errorf("compact windows require one visible panel")
	}
	m.applyMode(entry, mode)
	return nil
}

func (m *WorkspaceWindows) applyMode(entry *workspaceWindow, mode WindowMode) {
	entry.mode = mode
	_ = entry.workspace.SetWindowMode(mode)
	options := m.windowOptions(mode)
	entry.window.Native.SetFrameless(options.Frameless)
	title := options.Title
	if tab, ok := entry.view.UI.Lookup(entry.workspace.PanelTabID(entry.workspace.SinglePanel())); ok {
		if title == "" {
			title = tab.Text
		} else {
			title = tab.Text + " · " + title
		}
	}
	entry.window.Native.SetTitle(title)
	if m.options.CompactWindow != nil {
		entry.window.Native.SetMinSize(options.MinWidth, options.MinHeight)
		entry.window.Native.SetMaxSize(options.MaxWidth, options.MaxHeight)
	}
	if m.options.OnModeChange != nil {
		m.options.OnModeChange(entry.view, mode)
	}
	if err := entry.view.UI.Layout(entry.view.UI.Viewport); err != nil {
		m.report(err)
	}
}

func (m *WorkspaceWindows) windowOptions(mode WindowMode) application.WebviewWindowOptions {
	options := m.options.Window
	if mode != WindowWorkspace && m.options.CompactWindow != nil {
		options = *m.options.CompactWindow
	}
	if mode != WindowWorkspace {
		options.Frameless = true
	}
	return options
}
