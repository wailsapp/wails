//go:build windows

package directx

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphics"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/graphicsdriver"
	"golang.org/x/sys/windows"
	"image/color"
	"runtime"
	"syscall"
	"unsafe"
)

// HostedGraphics shares textures, shaders and the device between native windows.
// Each window retains its own DXGI swap chain and screen image. The host serializes
// calls on its window thread and flushes commands before selecting another window.
type HostedGraphics struct {
	*graphics11
	origin   *graphicsInfra // made with the device; what each window's is made from
	surfaces map[uintptr]*hostedSurface
	active   uintptr
	page     [4]float32 // the colour of what no frame covers
	pageDue  bool       // the buffer this frame draws in has yet to have it
}

type hostedSurface struct {
	infra *graphicsInfra
	image *image11
}

func NewHostedGraphics() (*HostedGraphics, error) {
	driver, err := NewGraphics()
	if err != nil {
		return nil, err
	}
	g, ok := driver.(*graphics11)
	if !ok {
		return nil, fmt.Errorf("hosted windows require Direct3D 11")
	}
	// A hosted window has no redirection surface only because it asked to be see-through.
	g.graphicsInfra.compositionAlpha = true
	return &HostedGraphics{graphics11: g, origin: g.graphicsInfra, surfaces: make(map[uintptr]*hostedSurface)}, nil
}

func (g *HostedGraphics) SelectWindow(hwnd uintptr) error {
	if hwnd == 0 {
		return fmt.Errorf("hosted window requires a live HWND")
	}
	if g.active == hwnd {
		return nil
	}
	if old := g.surfaces[g.active]; old != nil {
		old.image = g.screenImage
	}
	s := g.surfaces[hwnd]
	if s == nil {
		factory, err := g.origin.factory.QueryInterface(&_IID_IDXGIFactory)
		if err != nil {
			return err
		}
		infra, err := newGraphicsInfra((*_IDXGIFactory)(factory))
		if err != nil {
			(*_IDXGIFactory)(factory).Release()
			return err
		}
		infra.compositionAlpha = true
		s = &hostedSurface{infra: infra}
		g.surfaces[hwnd] = s
	}
	g.graphicsInfra, g.screenImage = s.infra, s.image
	g.SetWindow(hwnd)
	g.active = hwnd
	return nil
}

func (g *HostedGraphics) NewScreenFramebufferImage(w, h int) (graphicsdriver.Image, error) {
	image, err := g.graphics11.NewScreenFramebufferImage(w, h)
	if err == nil {
		g.surfaces[g.active].image = g.screenImage
	}
	return image, err
}

// ReleaseWindow follows disposal and flushing of its game-owned screen image.
func (g *HostedGraphics) ReleaseWindow(hwnd uintptr) {
	s := g.surfaces[hwnd]
	if s == nil {
		return
	}
	s.infra.release()
	delete(g.surfaces, hwnd)
	if g.active == hwnd {
		g.active = 0
		g.graphicsInfra, g.screenImage = g.origin, nil
		for next, remaining := range g.surfaces {
			g.graphicsInfra, g.screenImage = remaining.infra, remaining.image
			g.SetWindow(next)
			g.active = next
			break
		}
	}
}

const dxgiScalingNone _DXGI_SCALING = 1

// hostedSwapChain makes a window's swap chain leave its picture at its own size. The
// default, scaling, has the compositor stretch the last frame to a window that has just
// changed size, so that what should stay still moves until the next frame arrives. Past
// the end of its buffers the compositor shows black, so the buffers stay larger than
// the window, as a composition swap chain's do, and what a frame does not cover is the
// page's colour. The default stands where a system cannot do this.
func (g *graphicsInfra) hostedSwapChain(desc *_DXGI_SWAP_CHAIN_DESC, device unsafe.Pointer, window windows.HWND) (*_IDXGISwapChain, error) {
	if !g.compositionAlpha || desc.SwapEffect != _DXGI_SWAP_EFFECT_FLIP_SEQUENTIAL {
		return g.factory.CreateSwapChain(device, desc)
	}
	factory, err := g.factory.QueryInterface(&_IID_IDXGIFactory4)
	if err != nil || factory == nil {
		return g.factory.CreateSwapChain(device, desc)
	}
	f := (*_IDXGIFactory4)(factory)
	defer f.Release()
	unscaled := &_DXGI_SWAP_CHAIN_DESC1{
		Width:       desc.BufferDesc.Width,
		Height:      desc.BufferDesc.Height,
		Format:      desc.BufferDesc.Format,
		SampleDesc:  desc.SampleDesc,
		BufferUsage: desc.BufferUsage,
		BufferCount: desc.BufferCount,
		Scaling:     dxgiScalingNone,
		SwapEffect:  desc.SwapEffect,
		AlphaMode:   _DXGI_ALPHA_MODE_IGNORE,
		Flags:       desc.Flags,
	}
	var swapChain *_IDXGISwapChain
	r, _, _ := syscall.SyscallN(f.vtbl.CreateSwapChainForHwnd, uintptr(unsafe.Pointer(f)), uintptr(device), uintptr(window), uintptr(unsafe.Pointer(unscaled)), 0, 0, uintptr(unsafe.Pointer(&swapChain)))
	runtime.KeepAlive(unscaled)
	if uint32(r) != uint32(windows.S_OK) {
		return g.factory.CreateSwapChain(device, desc)
	}
	g.unscaled = true
	return swapChain, nil
}

// SetPage names the colour of a window's page for the frame about to be drawn.
func (g *HostedGraphics) SetPage(c color.NRGBA) {
	g.page = [4]float32{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255, float32(c.A) / 255}
	g.pageDue = g.graphicsInfra.unscaled
}

// DrawTriangles paints the whole of a buffer with the page, before a frame's first drawing.
func (g *HostedGraphics) DrawTriangles(dstID graphicsdriver.ImageID, srcIDs [graphics.ShaderSrcImageCount]graphicsdriver.ImageID, shaderID graphicsdriver.ShaderID, dstRegions []graphicsdriver.DstRegion, indexOffset int, blend graphicsdriver.Blend, uniforms []uint32) error {
	if dst := g.images[dstID]; g.pageDue && dst != nil && dst.screen {
		g.pageDue = false
		if err := dst.setAsRenderTarget(); err != nil {
			return err
		}
		syscall.SyscallN(g.deviceContext.vtbl.ClearRenderTargetView, uintptr(unsafe.Pointer(g.deviceContext)), uintptr(unsafe.Pointer(dst.renderTargetView)), uintptr(unsafe.Pointer(&g.page)))
	}
	return g.graphics11.DrawTriangles(dstID, srcIDs, shaderID, dstRegions, indexOffset, blend, uniforms)
}

// ReadScreenPixels reads the actual DXGI backbuffer, whose texture is owned by
// the swapchain rather than the screen image placeholder.
func (g *HostedGraphics) ReadScreenPixels(args []graphicsdriver.PixelsArgs) error {
	buffer, err := g.graphicsInfra.getBuffer(0, &_IID_ID3D11Texture2D)
	if err != nil {
		return err
	}
	texture := (*_ID3D11Texture2D)(buffer)
	defer texture.Release()
	image := &image11{graphics: g.graphics11, texture: texture, screen: true}
	return image.ReadPixels(args)
}
