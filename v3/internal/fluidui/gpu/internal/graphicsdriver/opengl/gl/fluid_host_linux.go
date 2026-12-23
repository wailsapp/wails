//go:build linux && !android

package gl

import (
	"errors"
	"fmt"
	"github.com/ebitengine/purego"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdevice"
	"golang.org/x/sys/unix"
	"strings"
)

// NewHostedContext binds the API of the context already made current by GTK.
// Library availability alone cannot decide whether that context uses ES.
func NewHostedContext(useES bool) (Context, error) {
	names := []string{"libGL.so.1", "libGL.so"}
	if useES {
		names = []string{"libGLESv2.so.2", "libGLESv2.so"}
	}
	var failures []error
	for _, name := range names {
		library, err := purego.Dlopen(name, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if useES {
			libGLES = library
		} else {
			libGL = library
		}
		ctx := &defaultContext{isES: useES}
		if err := ctx.LoadFunctions(); err != nil {
			return nil, err
		}
		address, err := ctx.getProcAddress("glGetString")
		if err != nil || address == 0 {
			return nil, fmt.Errorf("OpenGL host cannot query its device: %v", err)
		}
		var getString func(uint32) *byte
		purego.RegisterFunc(&getString, address)
		renderer := unix.BytePtrToString(getString(0x1F01))
		vendor := unix.BytePtrToString(getString(0x1F00))
		if renderer == "" {
			return nil, fmt.Errorf("OpenGL host has no current rendering context")
		}
		description := strings.ToLower(renderer + " " + vendor)
		software := false
		for _, marker := range []string{"llvmpipe", "softpipe", "swrast", "software", "swiftshader", "lavapipe", "gdi generic", "basic render", "mesa x11", "swr ("} {
			software = software || strings.Contains(description, marker)
		}
		graphicsdevice.Set(graphicsdevice.Info{API: "OpenGL", Description: renderer, Vendor: vendor, Software: software, Known: true})
		return ctx, nil
	}
	return nil, fmt.Errorf("load host OpenGL API: %w", errors.Join(failures...))
}
