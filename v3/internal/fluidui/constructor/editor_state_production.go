//go:build production

package constructor

import "github.com/wailsapp/wails/v3/internal/fluidui/workspaces"

// A production build has no registry of named properties to show, and links this
// package only for its model. These empty methods take the place of editor_state.go.

type appState struct{}

func statePanels() []workspaces.Panel { return nil }

func (*Editor) mountState() error { return nil }
func (*Editor) layoutState()      {}
func (*Editor) pollState() bool   { return false }
func (*Editor) stateBusy() bool   { return false }
func (*Editor) clearState()       {}
