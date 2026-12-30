// Maintained by fluidui's Ebitengine preparation script.
//go:build darwin

package mtl

import (
	"fmt"
	"runtime"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/cocoa"
)

var (
	sel_commandBufferError = objc.RegisterName("error")
	sel_errorDomain        = objc.RegisterName("domain")
	sel_errorCode          = objc.RegisterName("code")
)

// CommandBufferError owns Go copies of NSError metadata. It retains no native
// object and remains usable after the command buffer and autorelease pool end.
type CommandBufferError struct {
	Domain      string
	Code        int64
	Description string
}

func (e *CommandBufferError) Error() string {
	return fmt.Sprintf("metal: command buffer failed (%s %d): %s", e.Domain, e.Code, e.Description)
}

// Error snapshots the command buffer's NSError, or returns nil when it has none.
// Call while the command buffer is retained, before releasing it. A terminal
// Error status may have no NSError; the caller must still report that failure.
// https://developer.apple.com/documentation/metal/mtlcommandbuffer/error
func (cb CommandBuffer) Error() error {
	if cb.commandBuffer == 0 {
		return nil
	}
	// Observation can occur before Graphics.Begin creates its ordinary pool.
	// The temporary pool must be created and drained on the same OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := cocoa.NSAutoreleasePool_new()
	defer pool.Release()
	nativeError := cb.commandBuffer.Send(sel_commandBufferError)
	if nativeError == 0 {
		return nil
	}
	// NSString.String copies UTF-8 bytes into Go-owned strings.
	return &CommandBufferError{
		Domain:      cocoa.NSString{ID: nativeError.Send(sel_errorDomain)}.String(),
		Code:        objc.Send[int64](nativeError, sel_errorCode),
		Description: cocoa.NSString{ID: nativeError.Send(sel_localizedDescription)}.String(),
	}
}
