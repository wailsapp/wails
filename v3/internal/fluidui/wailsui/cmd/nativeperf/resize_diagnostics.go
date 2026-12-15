package main

import (
	"fmt"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// State belongs to the UI thread. Timeout diagnostics must also distinguish a
// stalled native loop from a live loop which never submitted the resized frame.
func (p *nativeProbe) resizeState() string {
	width, height := p.window.Native.Size()
	return fmt.Sprintf("native=%dx%d focused=%t layout=%dx%d pending=%+v updates=%d frames=%d lastFrame=%+v", width, height, p.window.Native.IsFocused(), p.lastLayoutWidth, p.lastLayoutHeight, p.pending, p.updates.Load(), p.frameCount, p.lastFrame)
}

func (p *nativeProbe) resizeTimeoutState() string {
	result := make(chan string, 1)
	go application.InvokeSync(func() { result <- p.resizeState() })
	select {
	case state := <-result:
		return state
	case <-time.After(time.Second):
		return fmt.Sprintf("native main loop did not answer; updates=%d", p.updates.Load())
	}
}
