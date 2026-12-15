//go:build android

package ui

// #cgo LDFLAGS: -lGLESv2
//
// #include <GLES2/gl2.h>
//
// static const char* glString(GLenum name) {
//   return (const char*)glGetString(name);
// }
import "C"

import (
	"fmt"
	"image"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/atlas"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/opengl"
)

// HostedGLGame draws with OpenGL ES into a surface an Android host owns, such as
// a GLSurfaceView. Every method runs on the host's GL thread, with the host's
// context current: the host makes the context, the surface and the swap.
type HostedGLGame struct{ game *hostedMobileGame }

func (u *UserInterface) NewHostedGLGame(game Game, host Host) (*HostedGLGame, error) {
	if host == nil {
		return nil, fmt.Errorf("fluidui host is required")
	}
	renderer := C.GoString(C.glString(C.GL_RENDERER))
	if renderer == "" {
		return nil, fmt.Errorf("fluidui host has no current OpenGL ES context")
	}
	vendor := C.GoString(C.glString(C.GL_VENDOR))
	graphicsdevice.Set(graphicsdevice.Info{API: "OpenGL", Description: renderer, Vendor: vendor, Known: true})
	graphics, err := opengl.NewGraphics()
	if err != nil {
		return nil, err
	}
	g, err := u.startHostedMobile(game, host, graphics, GraphicsLibraryOpenGL)
	if err != nil {
		return nil, err
	}
	return &HostedGLGame{game: g}, nil
}

// Activate selects this game. There is only one on Android.
func (g *HostedGLGame) Activate() {}

// Frame updates and draws the surface once. The host swaps it.
func (g *HostedGLGame) Frame() error {
	return g.game.frame(func(s HostFrame) {
		theDisplayInfo.Store(&displayInfoValues{width: float64(s.PixelWidth), height: float64(s.PixelHeight), scale: s.Scale})
	})
}

// SaveGPUResources asks the next frame to copy what the game has on the GPU into
// memory. After that frame, frames update and draw nothing until RestoreGPUResources
// or Resume.
func (g *HostedGLGame) SaveGPUResources() { atlas.SaveGPUResources() }

// GPUResourcesSaved reports whether a frame has saved them.
func (g *HostedGLGame) GPUResourcesSaved() bool { return atlas.AreGPUResourcesSaved() }

// RestoreGPUResources puts what was saved into the context now current, in the
// next frame. It reports whether anything was saved.
func (g *HostedGLGame) RestoreGPUResources() bool { return atlas.RestoreGPUResources() }

// Resume lets frames go on in the context that was kept, discarding what was saved.
func (g *HostedGLGame) Resume() { atlas.ResumeApp() }

// Capture is not available on Android: diagnostic captures run on the desktop.
func (g *HostedGLGame) Capture() (*image.RGBA, error) {
	return nil, fmt.Errorf("fluidui hosted capture is not available on Android")
}

// Close drains GPU work while the context is still current.
func (g *HostedGLGame) Close() error { return g.game.close() }

// Android's text editor reports its keys through the host's input, not through
// dispatchers.
func (u *UserInterface) setHostedKeyDispatchers()   {}
func (u *UserInterface) clearHostedKeyDispatchers() {}
