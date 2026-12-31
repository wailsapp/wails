//go:build darwin && !ios

package metal

import (
	"fmt"
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/cocoa"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/color"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/metal/ca"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver/metal/mtl"
)

// HostedGraphics shares textures, shaders and command buffers while retaining
// a stable view (including its display-link synchronization) for each NSWindow.
// All selection and frame submission is serialized on the AppKit main thread.
type HostedGraphics struct {
	*Graphics
	views map[uintptr]*view
}

func NewHostedGraphics() (*HostedGraphics, error) {
	if systemDefaultDeviceErr != nil {
		return nil, fmt.Errorf("metal device: %w", systemDefaultDeviceErr)
	}
	graphics := &Graphics{colorSpace: color.ColorSpaceSRGB, view: &view{hosted: true}}
	graphics.view.vsyncDisabled.Store(true)
	if err := graphics.view.initialize(systemDefaultDevice, graphics.colorSpace); err != nil {
		releaseHostedView(graphics.view)
		return nil, err
	}
	return &HostedGraphics{Graphics: graphics, views: make(map[uintptr]*view)}, nil
}

func (g *HostedGraphics) SelectWindow(window uintptr, dispatch func(func())) error {
	v := g.views[window]
	if v == nil {
		// The view made with the device is the first window's. After that g.view is
		// another window's, or was the last one's and is released.
		if v = g.view; v.window != 0 || v.ml.Layer() == nil {
			v = &view{hosted: true}
			v.vsyncDisabled.Store(true)
			if err := v.initialize(systemDefaultDevice, g.colorSpace); err != nil {
				releaseHostedView(v)
				return err
			}
		}
		v.runOnMainThread = dispatch
		v.setWindow(window)
		// The host schedules main-thread frames. Waiting on a display-link
		// callback here could block the same AppKit run loop which delivers it.
		v.setDisplaySyncEnabled(false)
		g.views[window] = v
	}
	g.view = v
	return nil
}

// SetScreenTransparent lets the window show through the selected view's layer.
func (g *HostedGraphics) SetScreenTransparent() { g.view.ml.SetOpaque(false) }

func (g *HostedGraphics) SetCapture(enabled bool) { g.view.ml.SetFramebufferOnly(!enabled) }
func (g *HostedGraphics) ReleaseWindow(window uintptr) {
	if v := g.views[window]; v != nil {
		releaseHostedView(v)
		delete(g.views, window)
	}
	for _, v := range g.views {
		g.view = v
		break
	}
}

// ReadScreenPixels explicitly stages the drawable for diagnostic capture.
// Normal framebuffers remain framebuffer-only and incur no readback allocation.
func (g *HostedGraphics) ReadScreenPixels(args []graphicsdriver.PixelsArgs) error {
	pool := cocoa.NSAutoreleasePool_new()
	defer pool.Release()
	if g.screenDrawable == (ca.MetalDrawable{}) {
		return fmt.Errorf("metal: no presented drawable to capture")
	}
	source := g.screenDrawable.Texture()
	for _, a := range args {
		texture := g.view.getMTLDevice().NewTextureWithDescriptor(mtl.TextureDescriptor{TextureType: mtl.TextureType2D, PixelFormat: mtl.PixelFormatBGRA8UNorm, Width: a.Region.Dx(), Height: a.Region.Dy(), StorageMode: storageMode})
		if texture == (mtl.Texture{}) {
			return fmt.Errorf("metal: capture texture allocation failed")
		}
		g.flushRenderCommandEncoderIfNeeded()
		g.flushCommandBufferIfNeeded(false)
		cb := g.cq.CommandBuffer()
		blit := cb.BlitCommandEncoder()
		blit.CopyFromTexture(source, 0, 0, mtl.Origin{X: a.Region.Min.X, Y: a.Region.Min.Y}, mtl.Size{Width: a.Region.Dx(), Height: a.Region.Dy(), Depth: 1}, texture, 0, 0, mtl.Origin{})
		blit.SynchronizeTexture(texture, 0, 0)
		blit.EndEncoding()
		cb.Commit()
		cb.WaitUntilCompleted()
		err := g.checkReadbackError(cb)
		if err == nil {
			err = texture.GetBytes(a.Pixels, 4*a.Region.Dx(), mtl.Region{Size: mtl.Size{Width: a.Region.Dx(), Height: a.Region.Dy(), Depth: 1}}, 0)
		}
		texture.Release()
		if err != nil {
			return err
		}
		for n := 0; n < len(a.Pixels); n += 4 {
			a.Pixels[n], a.Pixels[n+2] = a.Pixels[n+2], a.Pixels[n]
		}
	}
	return nil
}

// releaseHostedView leaves a view that may stay selected until the next window has one.
func releaseHostedView(v *view) {
	v.release()
	v.window = 0
	// NewMetalLayer owns a +1 retain independently of NSView's layer property.
	if layer := v.ml.Layer(); layer != nil {
		objc.Send[struct{}](objc.ID(uintptr(layer)), objc.RegisterName("release"))
		v.ml = ca.MetalLayer{}
	}
}
