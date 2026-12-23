//go:build production

package constructor

import "github.com/wailsapp/wails/v3/internal/fluidui/workspaces"

// A production build of a view links this package for its model and has no use for
// the Timeline panel, which needs the recorder. These empty types and methods take
// the place of editor_timeline.go, so viewtrace is not linked.

type timeline struct{ e *Editor }

func timelinePanels() []workspaces.Panel { return nil }

func (*Editor) mountTimeline() error { return nil }
func (*Editor) syncTimelinePanel()   {}
func (*Editor) layoutTimeline()      {}
func (*Editor) stopTrace()           {}
func (*Editor) timelineBusy() bool   { return false }
func (*Editor) pollTimeline() bool   { return false }

// FollowTrace does nothing: a production build cannot show a recording.
func (*Editor) FollowTrace(string) {}
