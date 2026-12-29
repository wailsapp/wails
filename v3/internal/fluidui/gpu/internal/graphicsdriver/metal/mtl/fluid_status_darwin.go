// Maintained by fluidui's Ebitengine preparation script.
//go:build darwin

package mtl

import (
	"fmt"

	"github.com/ebitengine/purego"
)

// objc's dependency init loads libobjc globally before this lookup. Cache the
// dispatcher, not a class's IMP: each call must still use Objective-C dispatch.
var commandBufferStatusMessage = func() uintptr {
	address, err := purego.Dlsym(purego.RTLD_DEFAULT, "objc_msgSend")
	if err != nil {
		panic(fmt.Errorf("mtl: resolve command buffer status dispatcher: %w", err))
	}
	return address
}()
