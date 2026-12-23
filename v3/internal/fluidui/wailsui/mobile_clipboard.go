//go:build darwin || (android && cgo)

package wailsui

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// queuedClipboard is a clipboard reached on another thread, which a frame must
// never wait for. On Android the clipboard is the activity's, on the main thread,
// and the main thread waits for the frame's thread while the activity pauses.
// Reads and writes run in order on a goroutine of their own; a read answers after
// the frame that asks, and a write lands before any later read.
type queuedClipboard struct {
	calls chan func()
	read  func() (string, bool)
	write func(string)
}

func newQueuedClipboard(read func() (string, bool), write func(string)) *queuedClipboard {
	c := &queuedClipboard{calls: make(chan func(), 16), read: read, write: write}
	go func() {
		for call := range c.calls {
			call()
		}
	}()
	return c
}

// ReadText is fluidui.Clipboard, for a caller that can wait. The toolkit reads through
// ReadTextAsync.
func (c *queuedClipboard) ReadText() (string, error) {
	done := make(chan struct{})
	var text string
	var err error
	c.ReadTextAsync(func(t string, e error) { text, err = t, e; close(done) })
	<-done
	return text, err
}

// ReadTextAsync is fluidui.AsyncClipboard.
func (c *queuedClipboard) ReadTextAsync(done func(string, error)) {
	c.calls <- func() {
		text, ok := c.read()
		if !ok {
			done("", fluidui.ErrClipboardUnavailable)
			return
		}
		done(text, nil)
	}
}

// WriteText is fluidui.Clipboard.
func (c *queuedClipboard) WriteText(text string) error {
	c.calls <- func() { c.write(text) }
	return nil
}
