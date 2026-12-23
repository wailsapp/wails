package gpu

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/hostinput"
	"runtime"
)

// KeyEvent and KeyStream are the local browser input bridge. Desktop
// hosts keep Ebitengine polling and native text input unchanged.
type KeyEvent = hostinput.Event
type KeyStream = hostinput.Stream
type KeyBatch = hostinput.Batch

// RegisterKeyboard enables ordered browser input for one host lifetime.
// Close the returned stream when the host closes. Native hosts return nil.
func RegisterKeyboard() *KeyStream {
	if runtime.GOOS != "js" {
		return nil
	}
	return hostinput.Register()
}

func PendingKeyboardEvents() bool { return hostinput.Pending() }
