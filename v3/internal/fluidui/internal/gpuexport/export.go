// Package gpuexport exports explicit software-driver PNG captures of the GPU renderer. It runs
// a real Ebitengine graphics loop; framebuffer readback happens only for these
// requested exports, never to paint widgets or present an interactive frame.
package gpuexport

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Options describes a fixed-size, deterministic sequence. Initialize and
// RenderFrame execute inside Draw after the graphics device is initialised.
// RenderFrame owns theme changes, Clear, and painting; its index starts at zero.
// Run must be called on the main thread and only once in a process, as required
// by Ebitengine. A working software graphics device and display connection are required.
// TestOnlySoftware must be explicitly enabled; hardware readback is prohibited.
type Options struct {
	Width, Height    int
	Scale            float64
	FontFile         string
	Smoothing        fluidui.FontSmoothing
	Theme            fluidui.Theme
	Frames, FPS      int
	Title            string
	TestOnlySoftware bool
	Initialize       func(*fluidui.Renderer) error
	RenderFrame      func(*fluidui.Renderer, int) error
	FramePath        func(int) string
}

// Evidence records a verified initialised device and completed framebuffer
// readbacks. Submission counters describe our backend, not driver draw calls.
type Evidence struct {
	Renderer            string         `json:"renderer"`
	Device              gpudevice.Info `json:"device"`
	Initialized         bool           `json:"initialized"`
	CompletedFrames     int            `json:"completed_frames"`
	Readbacks           int            `json:"readbacks"`
	PixelWidth          int            `json:"pixel_width"`
	PixelHeight         int            `json:"pixel_height"`
	DrawSubmissions     uint64         `json:"backend_draw_submissions"`
	Primitives          uint64         `json:"backend_primitives"`
	TextureUploads      uint64         `json:"bitmap_and_glyph_texture_uploads"`
	TextureUploadPixels uint64         `json:"uploaded_bitmap_and_glyph_pixels"`
	FirstFrameSHA256    string         `json:"first_frame_sha256"`
	LastFrameSHA256     string         `json:"last_frame_sha256"`
	CounterScope        string         `json:"counter_scope"`
	ReadbackScope       string         `json:"readback_scope"`
}

func (o Options) validate() error {
	if !o.TestOnlySoftware {
		return fmt.Errorf("PNG export requires explicit --software; hardware readback is disabled")
	}
	if o.Width < 1 || o.Height < 1 || o.Width > 4096 || o.Height > 2160 || math.IsNaN(o.Scale) || math.IsInf(o.Scale, 0) || o.Scale < .5 || o.Scale > 2 {
		return fmt.Errorf("GPU export requires width 1–4096, height 1–2160, and scale 0.5–2")
	}
	w, h := int(float64(o.Width)*o.Scale), int(float64(o.Height)*o.Scale)
	if w < 1 || h < 1 || int64(w)*int64(h) > gpudraw.MaxSurfacePixels {
		return fmt.Errorf("GPU export exceeds the %d-pixel surface limit or has an empty target", gpudraw.MaxSurfacePixels)
	}
	if o.Frames < 1 || o.Frames > 1800 || o.FPS < 1 || o.FPS > 60 {
		return fmt.Errorf("GPU export requires 1–1800 frames and 1–60 fps")
	}
	if o.RenderFrame == nil || o.FramePath == nil {
		return fmt.Errorf("GPU export requires a frame renderer and output path")
	}
	return nil
}

func Run(options Options) (Evidence, error) {
	if err := options.validate(); err != nil {
		return Evidence{}, err
	}
	policy, err := gpudevice.Configure(options.TestOnlySoftware)
	if err != nil {
		return Evidence{}, err
	}
	g := &exportGame{options: options, policy: policy, evidence: Evidence{
		Renderer:   "gpudraw + fluidui.NewGPURenderer",
		PixelWidth: int(float64(options.Width) * options.Scale), PixelHeight: int(float64(options.Height) * options.Scale),
		CounterScope:  "Backend command submissions and known bitmap/glyph uploads; these are not GPU driver counters",
		ReadbackScope: "Explicit PNG export only; SHA-256 hashes cover premultiplied RGBA framebuffer bytes",
	}}
	defer func() {
		if g.renderer != nil {
			g.renderer.Close()
		}
	}()
	title := options.Title
	if title == "" {
		title = "GPU frame export"
	}
	gpu.SetWindowTitle(title)
	gpu.SetWindowSize(options.Width, options.Height)
	gpu.SetWindowResizingMode(gpu.WindowResizingModeDisabled)
	gpu.SetVsyncEnabled(false)
	gpu.SetTPS(gpu.SyncWithFPS)
	gpu.SetRunnableOnUnfocused(true)
	err = gpu.RunGameWithOptions(g, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary()})
	if err != nil {
		return g.evidence, fmt.Errorf("GPU export loop: %w", err)
	}
	if g.err != nil {
		return g.evidence, g.err
	}
	if !g.evidence.Initialized || g.evidence.CompletedFrames != options.Frames {
		return g.evidence, fmt.Errorf("GPU export ended after %d of %d requested frames", g.evidence.CompletedFrames, options.Frames)
	}
	return g.evidence, nil
}

type exportGame struct {
	options  Options
	policy   *gpudevice.Policy
	renderer *fluidui.Renderer
	backend  *gpudraw.Backend
	evidence Evidence
	err      error
}

func (g *exportGame) Update() error {
	if g.err != nil || g.evidence.CompletedFrames >= g.options.Frames {
		return gpu.Termination
	}
	return nil
}

func (g *exportGame) Layout(_, _ int) (int, int) {
	return g.evidence.PixelWidth, g.evidence.PixelHeight
}

func (g *exportGame) initialize() error {
	device, err := g.policy.Verify()
	if err != nil {
		return err
	}
	g.evidence.Device = device
	backend, err := gpudraw.NewWithOptions(g.evidence.PixelWidth, g.evidence.PixelHeight, g.options.Scale, gpudraw.Options{FontFile: g.options.FontFile, Smoothing: g.options.Smoothing, SystemFonts: true})
	if err != nil {
		return err
	}
	g.backend = backend
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, g.evidence.PixelWidth, g.evidence.PixelHeight, g.options.Scale, g.options.Theme, backend)
	if err != nil {
		backend.Close()
		return err
	}
	g.renderer = renderer
	if g.options.Initialize != nil {
		if err := g.options.Initialize(renderer); err != nil {
			return err
		}
	}
	g.evidence.Initialized = true
	return nil
}

func (g *exportGame) Draw(screen *gpu.Image) {
	if g.err != nil || g.evidence.CompletedFrames >= g.options.Frames {
		return
	}
	if g.renderer == nil {
		if err := g.initialize(); err != nil {
			g.err = fmt.Errorf("initialise GPU export: %w", err)
			return
		}
	}
	frame := g.evidence.CompletedFrames
	if err := g.options.RenderFrame(g.renderer, frame); err != nil {
		g.err = fmt.Errorf("render GPU frame %d: %w", frame, err)
		return
	}
	target := g.backend.Image()
	// ReadPixels flushes submitted graphics commands and waits for their result.
	// Reading Renderer.Image is deliberately forbidden for a GPU renderer.
	pixels, err := readFramebuffer(target, g.evidence.Device)
	if err != nil {
		g.err = err
		return
	}
	g.evidence.Readbacks++
	stats := g.backend.Stats()
	g.evidence.DrawSubmissions, g.evidence.Primitives = stats.DrawCalls, stats.Primitives
	g.evidence.TextureUploads, g.evidence.TextureUploadPixels = stats.TextureUploads, stats.TextureUploadPixels
	if err := writePixels(g.options.FramePath(frame), pixels); err != nil {
		g.err = fmt.Errorf("write GPU frame %d: %w", frame, err)
		return
	}
	hash := sha256.Sum256(pixels.Pix)
	g.evidence.LastFrameSHA256 = hex.EncodeToString(hash[:])
	if frame == 0 {
		g.evidence.FirstFrameSHA256 = g.evidence.LastFrameSHA256
	}
	g.evidence.CompletedFrames++
	screen.DrawImage(target, nil)
}

// WritePNG captures one frame from an explicitly verified software device.
// Interactive presentation does not use this readback path.
func WritePNG(path string, target *gpu.Image, device gpudevice.Info) error {
	pixels, err := readFramebuffer(target, device)
	if err != nil {
		return err
	}
	return writePixels(path, pixels)
}

func readFramebuffer(target *gpu.Image, device gpudevice.Info) (*image.RGBA, error) {
	if !device.Verified || !device.Software || !device.TestOnlySoftware {
		return nil, fmt.Errorf("framebuffer readback requires an explicitly selected and verified software device")
	}
	if target == nil {
		return nil, fmt.Errorf("GPU export has no framebuffer")
	}
	bounds := target.Bounds()
	if bounds.Empty() || int64(bounds.Dx())*int64(bounds.Dy()) > gpudraw.MaxSurfacePixels {
		return nil, fmt.Errorf("GPU export framebuffer has invalid dimensions")
	}
	pixels := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	target.ReadPixels(pixels.Pix)
	return pixels, nil
}

func writePixels(path string, pixels *image.RGBA) error {
	if path == "" {
		return fmt.Errorf("GPU export PNG path is empty")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	encodeErr := png.Encode(file, pixels)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	return closeErr
}

func WriteEvidence(path string, evidence Evidence) error {
	data, err := json.MarshalIndent(evidence, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0644)
}
