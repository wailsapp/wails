//go:build android && cgo

package wailsui

import "time"

// frameScheduler is how a game says when it next needs a frame: zero for the next
// refresh, a positive delay, or negative to wait for input or its wake. Desktops
// and iOS have it in frame_schedule.go.
type frameScheduler interface {
	NextFrameDelay() time.Duration
	SetFrameWake(func())
}
