package window

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// WorkspaceWindowOptions supplies an empty workspace and its application shell
// for detached windows. Panels supply their own cross-window content factories.
type WorkspaceWindowOptions struct {
	Window application.WebviewWindowOptions
	// CompactWindow optionally supplies smaller native window dimensions and limits.
	CompactWindow *application.WebviewWindowOptions
	NewView       func() (*View, *fluidui.DockWorkspace, error)
	OnError       func(error)
	// DefaultMode applies when a tab is dragged outside all application windows.
	DefaultMode WindowMode
	// OnModeChange lets the application hide or restore its surrounding shell.
	OnModeChange func(*View, WindowMode)
	// AllowContentOnly opts into frameless content with application-supplied
	// move/close/dock controls. It requires OnModeChange.
	AllowContentOnly bool
}

// WorkspaceWindows connects native tab drags between an application's windows.
// Its methods belong to the native view thread on Windows, macOS and Linux GTK4.
type WorkspaceWindows struct {
	app     *application.App
	options WorkspaceWindowOptions
	main    *workspaceWindow
	windows map[*View]*workspaceWindow
	drags   map[string]*workspaceWindowDrag
	prefix  string
	serial  uint64
	closing bool
}

type workspaceWindow struct {
	window     *Window
	view       *View
	workspace  *fluidui.DockWorkspace
	allowClose atomic.Bool
	mode       WindowMode
	hiddenAt   uint64
}

type workspaceWindowDrag struct {
	source   *workspaceWindow
	drag     *fluidui.DockDrag
	failed   bool
	accepted bool
	mode     WindowMode
}

func NewWorkspaceWindows(app *application.App, options WorkspaceWindowOptions) *WorkspaceWindows {
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		panic(err)
	}
	return &WorkspaceWindows{app: app, options: options, windows: make(map[*View]*workspaceWindow), drags: make(map[string]*workspaceWindowDrag), prefix: hex.EncodeToString(nonce[:])}
}

// BindMain enables native drags on the primary view. Call from its NewView
// factory after its workspace has been mounted. The primary window stays open
// when its final tab is detached, providing a destination for docking back.
func (m *WorkspaceWindows) BindMain(window *Window, view *View, workspace *fluidui.DockWorkspace) error {
	if !WorkspaceWindowsSupported() {
		return ErrUnsupportedPlatform
	}
	if m.main != nil || m.app == nil || m.options.NewView == nil || window == nil || view == nil || workspace == nil {
		return fmt.Errorf("workspace windows require one primary window and a detached view factory")
	}
	m.main = &workspaceWindow{window: window, view: view, workspace: workspace}
	m.bind(m.main)
	return nil
}

func (m *WorkspaceWindows) bind(entry *workspaceWindow) {
	m.windows[entry.view] = entry
	entry.workspace.WindowActions = &fluidui.DockWindowActions{
		Detach:        func(panel string, mode fluidui.DockWindowMode) error { return m.Detach(entry.view, panel, mode) },
		DetachGroup:   func(group string, mode fluidui.DockWindowMode) error { return m.DetachGroup(entry.view, group, mode) },
		HiddenWindows: m.hiddenWindows,
	}
	if entry != m.main {
		entry.workspace.WindowActions.SetMode = func(mode fluidui.DockWindowMode) error { return m.SetMode(entry.view, mode) }
		entry.workspace.WindowActions.DockBack = func() error { return m.DockBack(entry.view) }
		entry.workspace.WindowActions.Close = func() error { return m.Hide(entry.view) }
	}
	entry.view.WindowChrome = &WindowChrome{
		Frameless: func() bool { return entry != m.main && m.windowOptions(entry.mode).Frameless },
		Drag:      entry.workspace.WindowDragAt,
	}
	update := entry.view.Update
	entry.view.Update = func() bool {
		changed := false
		if update != nil {
			changed = update()
		}
		if m.available(entry) && entry.mode != WindowWorkspace && entry.workspace.SinglePanel() == "" {
			m.applyMode(entry, WindowWorkspace)
			changed = true
		}
		return changed
	}
	entry.view.DragDrop = &DragDrop{
		Prepare: func(x, y float64) string {
			if !m.available(entry) {
				return ""
			}
			drag, err := entry.workspace.BeginNativeDragAt(x, y)
			if err != nil {
				return ""
			}
			m.serial++
			token := fmt.Sprintf("fluidui-workspace:%s:%d", m.prefix, m.serial)
			m.drags[token] = &workspaceWindowDrag{source: entry, drag: drag, mode: m.options.DefaultMode}
			return token
		},
		CanLeave: entry.workspace.CanLeaveAt,
		Label: func(token string) string {
			if transfer := m.drags[token]; transfer != nil && len(transfer.drag.PanelIDs()) > 1 {
				return "Move panel"
			}
			return "Move tab"
		},
		Over: func(token string, x, y float64) bool {
			transfer := m.drags[token]
			if transfer == nil || !m.available(entry) || !m.available(transfer.source) {
				entry.workspace.ClearTransferPreview()
				return false
			}
			_, _, err := entry.workspace.PreviewTransfer(transfer.drag, x, y)
			return err == nil
		},
		Leave: entry.workspace.ClearTransferPreview,
		Drop: func(token string, x, y float64) bool {
			transfer := m.drags[token]
			if transfer == nil || !m.available(entry) || !m.available(transfer.source) {
				entry.workspace.ClearTransferPreview()
				return false
			}
			defer m.clearPreviews()
			target, _, err := entry.workspace.PreviewTransfer(transfer.drag, x, y)
			if err == nil {
				err = transfer.drag.CommitTo(entry.workspace, target)
			}
			if err != nil {
				transfer.failed = true
				m.report(err)
				return false
			}
			transfer.accepted = true
			m.closeIfEmpty(transfer.source)
			return true
		},
		End: func(token string, _ bool, cancelled bool) {
			transfer := m.drags[token]
			delete(m.drags, token)
			m.clearPreviews()
			if transfer == nil {
				return
			}
			// GTK's delete-data result can report a completed move without our
			// destination receiving Drop. Only our committed transaction proves
			// acceptance; the private payload cannot be consumed by another app.
			if transfer.accepted || cancelled || transfer.failed || !m.available(transfer.source) {
				transfer.drag.Cancel()
				return
			}
			m.detach(transfer)
		},
	}
	entry.window.Native.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if entry.allowClose.Load() {
			return
		}
		event.Cancel()
		application.InvokeAsync(func() {
			if _, present := m.windows[entry.view]; !present {
				return
			}
			if entry == m.main {
				m.closeAll()
				return
			}
			if err := m.Hide(entry.view); err != nil {
				m.report(err)
			}
		})
	})
	closeView := entry.view.Close
	entry.view.Close = func() {
		entry.allowClose.Store(true)
		delete(m.windows, entry.view)
		for token, transfer := range m.drags {
			if transfer.source == entry {
				transfer.drag.Cancel()
				delete(m.drags, token)
			}
		}
		m.clearPreviews()
		if entry == m.main {
			m.closeAll()
		}
		if closeView != nil {
			closeView()
		}
	}
}

func (m *WorkspaceWindows) detach(transfer *workspaceWindowDrag) {
	if err := m.validateMode(transfer.mode); err != nil {
		transfer.drag.Cancel()
		m.report(err)
		return
	}
	options := m.windowOptions(transfer.mode)
	if options.Title == "" {
		options.Title = "Workspace"
	}
	if options.Width == 0 {
		options.Width = 1000
	}
	if options.Height == 0 {
		options.Height = 720
	}
	var window *Window
	var err error
	window, err = NewWindow(m.app, WindowOptions{Window: options, OnError: func(err error) {
		transfer.drag.Cancel()
		if !m.closing {
			m.report(err)
		}
	}, NewView: func() (*View, error) {
		if !m.available(transfer.source) {
			transfer.drag.Cancel()
			return nil, fmt.Errorf("source workspace closed before the detached window was ready")
		}
		view, workspace, e := m.options.NewView()
		if e != nil {
			transfer.drag.Cancel()
			return view, e
		}
		if view == nil || workspace == nil {
			transfer.drag.Cancel()
			return view, fmt.Errorf("detached view factory returned no view or workspace")
		}
		entry := &workspaceWindow{window: window, view: view, workspace: workspace}
		m.stageDetached(entry, transfer)
		return view, nil
	}})
	if err != nil {
		transfer.drag.Cancel()
		m.report(err)
	}
}

func (m *WorkspaceWindows) stageDetached(entry *workspaceWindow, transfer *workspaceWindowDrag) {
	m.bind(entry)
	view := entry.view
	closeView := view.Close
	view.Close = func() {
		transfer.drag.Cancel()
		closeView()
	}
	// The first update runs after GPU, accessibility and initial layout
	// setup. A failed native attachment must leave the source intact.
	update := view.Update
	view.Update = func() bool {
		view.Update = update
		if !m.available(entry) || !m.available(transfer.source) {
			transfer.drag.Cancel()
			entry.allowClose.Store(true)
			go entry.window.Native.Close()
			return false
		}
		if err := transfer.drag.CommitTo(entry.workspace, fluidui.DockTarget{Edge: fluidui.DockCenter, Index: -1}); err != nil {
			transfer.drag.Cancel()
			entry.allowClose.Store(true)
			m.report(err)
			go entry.window.Native.Close()
			return false
		}
		mode := transfer.mode
		if entry.workspace.SinglePanel() == "" {
			mode = WindowWorkspace
		}
		m.applyMode(entry, mode)
		m.closeIfEmpty(transfer.source)
		if update != nil {
			update()
		}
		return true
	}
}

// DockBack returns all of a detached window's tabs to the primary workspace.
// Closed tabs remain closed; their content remains available in its Tab list.
func (m *WorkspaceWindows) DockBack(view *View) error {
	entry := m.windows[view]
	if !m.registered(entry) || entry == m.main {
		return fmt.Errorf("detached workspace is unavailable")
	}
	panels := workspaceWindowPanels(entry.workspace.Layout())
	if len(panels) > 0 {
		target := fluidui.DockTarget{Edge: fluidui.DockRight, Index: -1}
		if err := entry.workspace.TransferPanels(m.main.workspace, panels, target); err != nil {
			return err
		}
	}
	entry.allowClose.Store(true)
	go entry.window.Native.Close()
	m.main.window.Native.Focus()
	return nil
}

// Focus unhides and raises the native window containing a registered view.
func (m *WorkspaceWindows) Focus(view *View) error {
	entry := m.windows[view]
	if !m.registered(entry) {
		return fmt.Errorf("workspace window is unavailable")
	}
	if entry.hiddenAt != 0 {
		entry.hiddenAt = 0
		entry.window.Native.Show()
	}
	entry.window.Native.Focus()
	return nil
}

func workspaceWindowPanels(layout fluidui.DockLayout) []string {
	var panels []string
	var visit func(*fluidui.DockNode)
	visit = func(node *fluidui.DockNode) {
		if node == nil {
			return
		}
		panels = append(panels, node.Tabs...)
		visit(node.First)
		visit(node.Second)
	}
	visit(layout.Root)
	for _, floating := range layout.Floating {
		visit(floating.Group)
	}
	for _, hidden := range layout.Hidden {
		visit(hidden.Group)
	}
	return panels
}

func (m *WorkspaceWindows) clearPreviews() {
	for _, entry := range m.windows {
		entry.workspace.ClearTransferPreview()
	}
}
func (m *WorkspaceWindows) closeIfEmpty(entry *workspaceWindow) {
	if entry == m.main || len(workspaceWindowPanels(entry.workspace.Layout())) != 0 {
		return
	}
	entry.allowClose.Store(true)
	go entry.window.Native.Close()
}
func (m *WorkspaceWindows) closeAll() {
	if m.closing {
		return
	}
	m.closing = true
	for _, transfer := range m.drags {
		transfer.drag.Cancel()
	}
	clear(m.drags)
	for _, entry := range m.windows {
		entry.allowClose.Store(true)
		go entry.window.Native.Close()
	}
}
func (m *WorkspaceWindows) report(err error) {
	if m.options.OnError != nil {
		m.options.OnError(err)
	}
}

func (m *WorkspaceWindows) available(entry *workspaceWindow) bool {
	return m.registered(entry) && entry.hiddenAt == 0
}

func (m *WorkspaceWindows) registered(entry *workspaceWindow) bool {
	return entry != nil && !m.closing && !entry.allowClose.Load() && m.windows[entry.view] == entry
}
